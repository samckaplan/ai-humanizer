package launcher

// 外部服务(0.3.4,HF 讨论 #11):用户已经在跑一个装着 humanizer 模型的 OpenAI 兼容服务(LM Studio、
// llama-server、Ollama、vLLM……),App 不再拉起自带的 llama.cpp,改写请求经启动器反代到那个服务的
// /chat/completions(流式)。网页还是只和 127.0.0.1 上的启动器说话(CSP、跨域、Host/Origin 检查都不变),
// 外部服务不用开 CORS;API key 只在启动器里加到请求头上,不进浏览器。
//
// 设置存在 settings.json 的 "external" 里;API key 单独存在数据目录的 external-api-key(权限 0600)。

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
)

// ExternalSettings:settings.json 里的 "external"。
type ExternalSettings struct {
	Provider string `json:"provider,omitempty"`
	Enabled  bool   `json:"enabled"`
	URL      string `json:"url,omitempty"`   // 规范化后的基地址,比如 http://localhost:1234/v1
	Model    string `json:"model,omitempty"` // 请求里的 model;空 = 网页不带(服务端用当前加载的模型)
}

type externalStatus struct {
	Provider string `json:"provider"`
	Enabled  bool   `json:"enabled"`
	URL      string `json:"url"`
	Model    string `json:"model"`
	HasKey   bool   `json:"has_key"`
}

const externalKeyFile = "external-api-key"

// externalKeyPath:key 跟着运行目录走(换运行目录时 storage.go 的 moveExternalKey 把它搬过去)。
func (a *App) externalKeyPath() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return filepath.Join(a.dataDir, externalKeyFile)
}

func (a *App) loadExternalKey() string {
	b, err := os.ReadFile(a.externalKeyPath())
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

func (a *App) saveExternalKey(key string) error {
	p := a.externalKeyPath()
	if key == "" {
		if err := os.Remove(p); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, []byte(key), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, p)
}

// externalOn:调用方持有 a.mu。
func (a *App) externalOn() bool {
	e := a.settings.External
	return e != nil && e.Enabled && e.URL != ""
}

func (a *App) externalStatusLocked() *externalStatus {
	s := &externalStatus{HasKey: a.extKey != ""}
	if e := a.settings.External; e != nil {
		s.Enabled, s.URL, s.Model = a.externalOn(), e.URL, e.Model
		s.Provider = e.Provider
		if isOpenRouterURL(e.URL) {
			s.Provider = "openrouter"
		}
	}
	return s
}

// normalizeExternalURL 把用户填的地址整理成 OpenAI 兼容的基地址:
//
//	localhost:1234                          → http://localhost:1234/v1
//	http://localhost:1234/                  → http://localhost:1234/v1
//	http://127.0.0.1:1234/v1/chat/completions → http://127.0.0.1:1234/v1
//	http://host:11434/v1/                   → http://host:11434/v1
func normalizeExternalURL(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", errors.New("empty")
	}
	if !strings.Contains(s, "://") {
		s = "http://" + s
	}
	u, err := url.Parse(s)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return "", errors.New("bad_url")
	}
	if u.User != nil {
		return "", errors.New("bad_url") // 密码请填 API key,不要放进地址
	}
	p := strings.TrimRight(u.Path, "/")
	for _, suffix := range []string{"/chat/completions", "/completions", "/models"} {
		p = strings.TrimSuffix(p, suffix)
	}
	p = strings.TrimRight(p, "/")
	if p == "" {
		p = "/v1"
	}
	u.Path, u.RawPath, u.RawQuery, u.Fragment = p, "", "", ""
	return u.String(), nil
}

// 外部服务的连接:只限制建连和读响应头之前的部分;生成本身(长文、慢机器)不设总时限,用户可以随时停止。
var externalTransport http.RoundTripper = &http.Transport{
	Proxy:                 http.ProxyFromEnvironment, // localhost / 127.0.0.1 永远不走代理
	DialContext:           (&net.Dialer{Timeout: 5 * time.Second}).DialContext,
	TLSHandshakeTimeout:   10 * time.Second,
	MaxIdleConnsPerHost:   2,
	IdleConnTimeout:       60 * time.Second,
	ResponseHeaderTimeout: 0,
}

// externalProxy:/api/v1/chat/completions → <base>/chat/completions。
func (a *App) externalProxy(base *url.URL, key string) http.Handler {
	proxy := &httputil.ReverseProxy{
		Rewrite: func(pr *httputil.ProxyRequest) {
			sub := strings.TrimPrefix(pr.In.URL.Path, "/api/v1")
			pr.Out.URL.Scheme = base.Scheme
			pr.Out.URL.Host = base.Host
			pr.Out.URL.Path = strings.TrimRight(base.Path, "/") + sub
			pr.Out.URL.RawPath = ""
			pr.Out.URL.RawQuery = ""
			pr.Out.Host = base.Host
			for _, h := range []string{"Origin", "Referer", "Cookie", "X-Humanizer", "Authorization"} {
				pr.Out.Header.Del(h)
			}
			if key != "" {
				pr.Out.Header.Set("Authorization", "Bearer "+key)
			}
		},
		Transport:     externalTransport,
		FlushInterval: -1,
		ModifyResponse: func(r *http.Response) error {
			// 外部服务给的 CORS / Cookie 头对同源网页没用,也别带回来
			for _, h := range []string{"Access-Control-Allow-Origin", "Access-Control-Allow-Credentials", "Set-Cookie"} {
				r.Header.Del(h)
			}
			return nil
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			if r.Context().Err() != nil { // 用户点了停止
				return
			}
			writeJSON(w, http.StatusBadGateway, map[string]any{"error": map[string]any{
				"code": 502, "type": "external_unreachable", "url": base.String(),
				"message": "连不上外部服务 " + base.String() + ":" + err.Error(),
			}})
		},
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if isOpenRouterURL(base.String()) {
			var body map[string]any
			if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body) != nil {
				writeJSON(w, 400, map[string]any{"error": map[string]any{"message": "Invalid request"}})
				return
			}
			model, _ := body["model"].(string)
			models, _, err := probeExternal(r.Context(), base.String(), key)
			if err != nil {
				writeJSON(w, 503, map[string]any{"error": map[string]any{"message": "OpenRouter model catalog unavailable; request stopped."}})
				return
			}
			if !slices.Contains(models, model) {
				writeJSON(w, 400, map[string]any{"error": map[string]any{"message": "Select a verified free OpenRouter model."}})
				return
			}
			// Keep model fallback lists and paid plugins outside the free-only request contract.
			safe := map[string]any{}
			for _, name := range []string{"model", "messages", "temperature", "top_p", "max_tokens", "stream"} {
				if value, ok := body[name]; ok {
					safe[name] = value
				}
			}
			data, _ := json.Marshal(safe)
			r.Body = io.NopCloser(bytes.NewReader(data))
			r.ContentLength = int64(len(data))
		}
		proxy.ServeHTTP(w, r)
	})
}

// probeExternal:GET <base>/models,确认服务在、key 对,顺便拿模型列表。
func probeExternal(ctx context.Context, base, key string) ([]string, int, error) {
	ctx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "GET", strings.TrimRight(base, "/")+"/models", nil)
	if err != nil {
		return nil, 0, err
	}
	if key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
	}
	resp, err := (&http.Client{Transport: externalTransport, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}).Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if resp.StatusCode != 200 {
		msg := strings.TrimSpace(string(body))
		var j struct {
			Error any `json:"error"`
		}
		if json.Unmarshal(body, &j) == nil && j.Error != nil {
			if m, ok := j.Error.(map[string]any); ok && m["message"] != nil {
				msg = fmt.Sprint(m["message"])
			} else {
				msg = fmt.Sprint(j.Error)
			}
		}
		if len(msg) > 300 {
			msg = msg[:300]
		}
		return nil, resp.StatusCode, fmt.Errorf("HTTP %d %s", resp.StatusCode, msg)
	}
	ids, err := externalModelIDs(body, isOpenRouterURL(base))
	return ids, resp.StatusCode, err
}

func externalModelIDs(body []byte, freeOnly bool) ([]string, error) {
	var list struct {
		Data []struct {
			ID      string `json:"id"`
			Pricing struct {
				Prompt     *string `json:"prompt"`
				Completion *string `json:"completion"`
			} `json:"pricing"`
		} `json:"data"`
		Models []struct {
			Name string `json:"name"`
		} `json:"models"`
	}
	if json.Unmarshal(body, &list) != nil {
		return nil, errors.New("not an OpenAI-compatible /models response")
	}
	zero := func(s *string) bool {
		if s == nil {
			return false
		}
		n, err := strconv.ParseFloat(*s, 64)
		return err == nil && n == 0
	}
	var ids []string
	for _, m := range list.Data {
		if m.ID != "" && (!freeOnly || ((m.ID == "openrouter/free" || strings.HasSuffix(m.ID, ":free")) && zero(m.Pricing.Prompt) && zero(m.Pricing.Completion))) {
			ids = append(ids, m.ID)
		}
	}
	if !freeOnly {
		for _, m := range list.Models {
			if m.Name != "" {
				ids = append(ids, m.Name)
			}
		}
	}
	sort.Strings(ids)
	return slices.Compact(ids), nil
}

func isOpenRouterURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Scheme == "https" && strings.EqualFold(u.Hostname(), "openrouter.ai") && (u.Port() == "" || u.Port() == "443") && u.Path == "/api/v1"
}

func providerURL(provider, raw string) (string, error) {
	defaults := map[string]string{"openrouter": "https://openrouter.ai/api/v1", "lmstudio": "http://127.0.0.1:1234/v1", "ollama": "http://127.0.0.1:11434/v1"}
	if provider != "" && provider != "custom" && defaults[provider] == "" {
		return "", errors.New("bad provider")
	}
	if strings.TrimSpace(raw) == "" {
		raw = defaults[provider]
	}
	base, err := normalizeExternalURL(raw)
	if err != nil || (provider == "openrouter" && !isOpenRouterURL(base)) {
		return "", errors.New("bad url")
	}
	return base, nil
}

func sameExternalOrigin(a, b string) bool {
	x, e1 := url.Parse(a)
	y, e2 := url.Parse(b)
	return e1 == nil && e2 == nil && x.Scheme == y.Scheme && strings.EqualFold(x.Host, y.Host)
}

// enterExternal:停掉自带引擎、暂停下载(半截文件留着),直接就绪。
func (a *App) enterExternal() {
	a.stopEngine()
	a.pauseDownload()
	a.mu.Lock()
	a.phase = phaseReady
	a.errInfo = nil
	a.engInfo = engineInfo{Backend: "external", ReadyAt: time.Now()}
	if e := a.settings.External; e != nil {
		a.engInfo.Device = e.URL
	}
	a.mu.Unlock()
	a.writeInstance()
	a.logf("使用外部服务 %s,自带引擎不启动", a.engInfo.Device)
}

func (a *App) handleExternalGet(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	s := a.externalStatusLocked()
	a.mu.Unlock()
	writeJSON(w, 200, s)
}

// POST /app/external {enabled, url, model, api_key?}:api_key 不给 = 不改,给空串 = 清除。
func (a *App) handleExternalSet(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Provider string  `json:"provider"`
		Enabled  bool    `json:"enabled"`
		URL      string  `json:"url"`
		Model    string  `json:"model"`
		APIKey   *string `json:"api_key"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&req); err != nil {
		writeJSON(w, 400, map[string]any{"error": "bad json", "code": "bad_json"})
		return
	}
	// 正在换存储位置(停引擎、搬模型、按新位置重新开机)时不让开关外部服务:
	// 否则这边一关,boot() 会拿着搬到一半的模型文件拉起自带引擎。
	if !a.pathsMu.TryLock() {
		writeJSON(w, 409, map[string]any{"error": "storage location is being changed", "code": "paths_busy"})
		return
	}
	defer a.pathsMu.Unlock()
	base := ""
	if strings.TrimSpace(req.URL) != "" || req.Enabled {
		u, err := providerURL(req.Provider, req.URL)
		if err != nil {
			writeJSON(w, 400, map[string]any{"error": "bad url", "code": "bad_url"})
			return
		}
		base = u
	}
	model := strings.TrimSpace(req.Model)
	if len(model) > 256 {
		writeJSON(w, 400, map[string]any{"error": "model name too long", "code": "bad_model"})
		return
	}
	a.mu.Lock()
	previousURL := ""
	previousKey := a.extKey
	if a.settings.External != nil {
		previousURL = a.settings.External.URL
	}
	a.mu.Unlock()
	if req.APIKey == nil && !sameExternalOrigin(previousURL, base) {
		empty := ""
		req.APIKey = &empty
	}
	if req.APIKey != nil {
		key := strings.TrimSpace(*req.APIKey)
		if len(key) > 4096 || strings.ContainsAny(key, "\r\n") {
			writeJSON(w, 400, map[string]any{"error": "bad api key", "code": "bad_key"})
			return
		}
		if err := a.saveExternalKey(key); err != nil {
			writeJSON(w, 500, map[string]any{"error": err.Error(), "code": "save_failed"})
			return
		}
		a.mu.Lock()
		a.extKey = key
		a.mu.Unlock()
	}
	a.mu.Lock()
	was := a.externalOn()
	s := a.settings
	s.External = &ExternalSettings{Provider: req.Provider, Enabled: req.Enabled, URL: base, Model: model}
	a.mu.Unlock()
	if err := saveSettings(a.settingsPath(), s); err != nil {
		if req.APIKey != nil {
			_ = a.saveExternalKey(previousKey)
			a.mu.Lock()
			a.extKey = previousKey
			a.mu.Unlock()
		}
		writeJSON(w, 500, map[string]any{"error": "Could not save provider settings", "code": "save_failed"})
		return
	}
	a.mu.Lock()
	a.settings = s
	now := a.externalOn()
	a.restarts = 0
	a.mu.Unlock()
	switch {
	case now:
		a.enterExternal() // 换了地址/模型也重新记一下
	case was:
		a.logf("关闭外部服务,恢复自带引擎")
		a.mu.Lock()
		a.engInfo = engineInfo{}
		a.mu.Unlock()
		a.boot()
	}
	a.mu.Lock()
	st := a.externalStatusLocked()
	a.mu.Unlock()
	writeJSON(w, 200, st)
}

// POST /app/external/test {url, api_key?}:api_key 不给就用已保存的。
func (a *App) handleExternalTest(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Provider string  `json:"provider"`
		URL      string  `json:"url"`
		APIKey   *string `json:"api_key"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&req); err != nil {
		writeJSON(w, 400, map[string]any{"ok": false, "code": "bad_json"})
		return
	}
	base, err := providerURL(req.Provider, req.URL)
	if err != nil {
		writeJSON(w, 200, map[string]any{"ok": false, "code": "bad_url"})
		return
	}
	a.mu.Lock()
	key := a.extKey
	if a.settings.External == nil || !sameExternalOrigin(a.settings.External.URL, base) {
		key = ""
	}
	a.mu.Unlock()
	if req.APIKey != nil {
		key = strings.TrimSpace(*req.APIKey)
	}
	models, status, err := probeExternal(r.Context(), base, key)
	if err != nil {
		code := "unreachable"
		switch {
		case status == 401 || status == 403:
			code = "auth"
		case status != 0:
			code = "http"
		}
		writeJSON(w, 200, map[string]any{"ok": false, "code": code, "url": base, "message": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "url": base, "models": models})
}
