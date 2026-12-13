package launcher

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type ollamaPreset struct {
	ID        string `json:"id"`
	Label     string `json:"label"`
	Size      int64  `json:"size,omitempty"`
	Installed bool   `json:"installed"`
	Ctx       int    `json:"context,omitempty"`
}

var ollamaPresets = []ollamaPreset{
	{ID: "hf.co/akhaliq/open-humanizer-4b:Q4_K_M", Label: "Open Humanizer 4B"},
	{ID: "hf.co/gohumanize/gohumanize-open-humanizer:Q4_K_M", Label: "GoHumanize 4B"},
	{ID: "hf.co/jialinyyzz/humanizer:Q4_K_M", Label: "Original Humanizer 12B"},
}

var ollamaHTTP = &http.Client{
	Transport: &http.Transport{
		DialContext:           (&net.Dialer{Timeout: 2 * time.Second}).DialContext,
		ResponseHeaderTimeout: 3 * time.Minute,
		IdleConnTimeout:       45 * time.Second,
	},
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

func ollamaRequest(ctx context.Context, path string, payload any) (*http.Response, error) {
	port := os.Getenv("HUMANIZER_OLLAMA_PORT")
	if port == "" {
		port = "11434"
	}
	n, err := strconv.Atoi(port)
	if err != nil || n < 1 || n > 65535 {
		return nil, errors.New("Invalid local Ollama port")
	}
	var body io.Reader
	method := http.MethodGet
	if payload != nil {
		b, err := json.Marshal(payload)
		if err != nil {
			return nil, err
		}
		body, method = bytes.NewReader(b), http.MethodPost
	}
	req, err := http.NewRequestWithContext(ctx, method, fmt.Sprintf("http://127.0.0.1:%d%s", n, path), body)
	if err != nil {
		return nil, err
	}
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return ollamaHTTP.Do(req)
}

func ollamaJSON(ctx context.Context, path string, body any, dst any) error {
	res, err := ollamaRequest(ctx, path, body)
	if err != nil {
		return errors.New("Start Ollama and refresh")
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("Ollama %s returned HTTP %d", path, res.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(res.Body, 8<<20)).Decode(dst)
}

func ollamaLocal(ctx context.Context) error {
	var status struct {
		Cloud struct{ Disabled bool } `json:"cloud"`
	}
	if err := ollamaJSON(ctx, "/api/status", nil, &status); err != nil {
		return err
	}
	if !status.Cloud.Disabled {
		return errors.New("Enable local-only mode in Ollama and restart it. Set OLLAMA_NO_CLOUD=1 when starting Ollama from a terminal")
	}
	return nil
}

func ollamaCatalog(ctx context.Context) ([]ollamaPreset, error) {
	presets := append([]ollamaPreset(nil), ollamaPresets...)
	if err := ollamaLocal(ctx); err != nil {
		return presets, err
	}
	var tags struct {
		Models []struct {
			Name        string `json:"name"`
			Model       string `json:"model"`
			Size        int64  `json:"size"`
			RemoteHost  string `json:"remote_host"`
			RemoteModel string `json:"remote_model"`
		} `json:"models"`
	}
	if err := ollamaJSON(ctx, "/api/tags", nil, &tags); err != nil {
		return presets, err
	}
	for i := range presets {
		for _, model := range tags.Models {
			name := model.Model
			if name == "" {
				name = model.Name
			}
			if strings.EqualFold(name, presets[i].ID) && model.Size > 0 && model.RemoteHost == "" && model.RemoteModel == "" {
				presets[i].Installed, presets[i].Size, presets[i].ID = true, model.Size, name
				break
			}
		}
	}
	return presets, nil
}

func ollamaCapacity(ram uint64, weights int64, info map[string]any) int {
	arch, _ := info["general.architecture"].(string)
	number := func(key string) int {
		n, _ := info[arch+"."+key].(float64)
		if n > 0 && n <= 1<<20 {
			return int(n)
		}
		return 0
	}
	modelLimit := number("context_length")
	if modelLimit == 0 {
		modelLimit = 8192
	}
	layers, heads := number("block_count"), number("attention.head_count_kv")
	dim := number("attention.key_length") + number("attention.value_length")
	if dim == 0 && number("attention.head_count") > 0 {
		dim = 2 * (number("embedding_length") / number("attention.head_count"))
	}
	perToken := int64(256 << 10) // Conservative fallback for missing GGUF KV metadata.
	if layers > 0 && heads > 0 && dim > 0 {
		perToken = max(64<<10, int64(layers)*int64(heads)*int64(dim)*3)
	}
	if ram == 0 {
		ram = 8 * gib
	}
	available := int64(ram) - max(int64(3*gib), int64(ram)/4) - weights - int64(gib)
	if available < perToken*2048 {
		return 0
	}
	return min(modelLimit, int(available/perToken)/1024*1024)
}

func ollamaReady(ctx context.Context, model ollamaPreset, ram uint64) (ollamaPreset, error) {
	var show struct {
		Info        map[string]any `json:"model_info"`
		RemoteHost  string         `json:"remote_host"`
		RemoteModel string         `json:"remote_model"`
	}
	if err := ollamaJSON(ctx, "/api/show", map[string]string{"model": model.ID}, &show); err != nil {
		return model, err
	}
	if show.RemoteHost != "" || show.RemoteModel != "" {
		return model, errors.New("Choose a Humanizer model installed locally")
	}
	model.Ctx = ollamaCapacity(ram, model.Size, show.Info)
	if model.Ctx < 2048 {
		return model, errors.New("This model needs more available RAM. Select a 4B Humanizer")
	}
	return model, nil
}

func (a *App) startOllama() {
	ctx, cancel := context.WithTimeout(a.rootCtx, 6*time.Second)
	defer cancel()
	a.mu.Lock()
	saved := a.settings.OllamaModel
	a.mu.Unlock()
	if saved == "" {
		return
	}
	presets, err := ollamaCatalog(ctx)
	if err != nil {
		return
	}
	for _, model := range presets {
		if model.Installed && strings.EqualFold(saved, model.ID) {
			model, err = ollamaReady(ctx, model, a.sys.RAMBytes)
			if err == nil {
				a.mu.Lock()
				if a.ollamaModel.ID == "" {
					a.ollamaModel, a.phase = model, phaseReady
				}
				a.mu.Unlock()
			}
			return
		}
	}
}

func (a *App) handleOllamaModels(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 6*time.Second)
	defer cancel()
	models, err := ollamaCatalog(ctx)
	message := ""
	if err != nil {
		message = err.Error()
	}
	writeJSON(w, 200, map[string]any{"models": models, "message": message})
}

func (a *App) handleOllamaSelect(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Model string `json:"model"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&req); err != nil {
		writeJSON(w, 400, map[string]string{"error": "Invalid model selection"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	models, err := ollamaCatalog(ctx)
	if err != nil {
		writeJSON(w, 503, map[string]string{"error": err.Error()})
		return
	}
	for _, model := range models {
		if !model.Installed || !strings.EqualFold(model.ID, req.Model) {
			continue
		}
		model, err = ollamaReady(ctx, model, a.sys.RAMBytes)
		if err != nil {
			writeJSON(w, 422, map[string]string{"error": err.Error()})
			return
		}
		a.pathsMu.Lock()
		a.mu.Lock()
		settings := a.settings
		settings.OllamaModel = model.ID
		p := a.dataDir
		a.mu.Unlock()
		err = saveSettings(filepath.Join(p, "settings.json"), settings)
		if err == nil {
			a.mu.Lock()
			a.settings.OllamaModel, a.ollamaModel, a.phase = model.ID, model, phaseReady
			a.mu.Unlock()
		}
		a.pathsMu.Unlock()
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": "Could not save the model selection"})
			return
		}
		writeJSON(w, 200, model)
		return
	}
	writeJSON(w, 400, map[string]string{"error": "Choose an installed Humanizer from the Ollama presets"})
}

const ollamaInstruction = "You are an editor. Rewrite the user's entire draft in its original language. Keep its meaning, names, numbers, units, quotations, uncertainty, links, and formatting. Copy every [[HZ_LOCK_…]] placeholder exactly. Do not invent claims or quotations. Return only the complete rewritten draft."

func ollamaGeneration(model ollamaPreset, draft string, window, output int, retry bool) (string, map[string]any) {
	options := map[string]any{"num_ctx": window, "num_predict": output, "temperature": 0.2}
	body := map[string]any{"model": model.ID, "options": options, "stream": true,
		"truncate": false, "shift": false, "think": false}
	if retry {
		options["temperature"] = 0.4
	}
	switch {
	case strings.EqualFold(model.ID, ollamaPresets[2].ID):
		options["temperature"], options["top_p"], options["top_k"] = 1.0, 0.95, 0
		options["min_p"], options["repeat_penalty"], options["stop"] = 0, 1, []string{}
		body["prompt"], body["raw"] = BuildPrompt(draft), true
		return "/api/generate", body
	case strings.EqualFold(model.ID, ollamaPresets[1].ID):
		options["top_p"], options["stop"] = 0.9, []string{"<|im_end|>"}
		body["prompt"] = "<|im_start|>system\n" + ollamaInstruction + "<|im_end|>\n<|im_start|>user\n" +
			draft + "<|im_end|>\n<|im_start|>assistant\n<think>\n\n</think>\n\n"
		body["raw"] = true
		return "/api/generate", body
	default:
		body["messages"] = []map[string]string{
			{"role": "system", "content": ollamaInstruction}, {"role": "user", "content": draft},
		}
		return "/api/chat", body
	}
}

func (a *App) handleOllamaCompletion(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Draft  string `json:"draft"`
		Model  string `json:"model"`
		Window int    `json:"context"`
		Output int    `json:"output"`
		Retry  bool   `json:"retry"`
	}
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20))
	d.DisallowUnknownFields()
	if err := d.Decode(&req); err != nil || strings.TrimSpace(req.Draft) == "" {
		writeJSON(w, 400, map[string]string{"error": "Invalid rewrite request"})
		return
	}
	a.mu.Lock()
	model := a.ollamaModel
	a.mu.Unlock()
	if model.ID == "" || !strings.EqualFold(req.Model, model.ID) {
		writeJSON(w, 409, map[string]string{"error": "Select the Ollama model again"})
		return
	}
	if req.Window < 2048 || req.Window > model.Ctx || req.Output < 128 || req.Output > req.Window-256 {
		writeJSON(w, 422, map[string]string{"error": "The draft exceeds the model’s current context budget"})
		return
	}
	if strings.EqualFold(model.ID, ollamaPresets[1].ID) {
		for _, token := range []string{"<|im_start|>", "<|im_end|>", "<|endoftext|>"} {
			if strings.Contains(req.Draft, token) {
				writeJSON(w, 400, map[string]string{"error": "GoHumanize cannot rewrite text containing chat control tokens"})
				return
			}
		}
	}
	if !a.ollamaBusy.CompareAndSwap(false, true) {
		writeJSON(w, 409, map[string]string{"error": "A rewrite is already running"})
		return
	}
	defer a.ollamaBusy.Store(false)
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	err := ollamaLocal(ctx)
	cancel()
	if err != nil {
		writeJSON(w, 503, map[string]string{"error": err.Error()})
		return
	}
	path, body := ollamaGeneration(model, req.Draft, req.Window, req.Output, req.Retry)
	upstream, err := ollamaRequest(r.Context(), path, body)
	if err != nil {
		writeJSON(w, 502, map[string]string{"error": "Could not start the Ollama rewrite. Check that Ollama is running"})
		return
	}
	defer upstream.Body.Close()
	if upstream.StatusCode != 200 {
		var failure struct{ Error string }
		_ = json.NewDecoder(io.LimitReader(upstream.Body, 4096)).Decode(&failure)
		detail := strings.ToLower(failure.Error)
		if strings.Contains(detail, "context") && (strings.Contains(detail, "exceed") ||
			strings.Contains(detail, "too long") || strings.Contains(detail, "too large")) {
			writeJSON(w, 422, map[string]string{"code": "context_overflow", "error": "The draft exceeded Ollama’s context window"})
			return
		}
		writeJSON(w, upstream.StatusCode, map[string]string{"error": fmt.Sprintf("Ollama could not run this rewrite (HTTP %d)", upstream.StatusCode)})
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	flusher, _ := w.(http.Flusher)
	send := func(event map[string]any) {
		b, _ := json.Marshal(event)
		_, _ = fmt.Fprintf(w, "data: %s\n\n", b)
		if flusher != nil {
			flusher.Flush()
		}
	}
	scanner := bufio.NewScanner(upstream.Body)
	scanner.Buffer(make([]byte, 16<<10), 1<<20)
	for scanner.Scan() {
		var chunk struct {
			Error    string                   `json:"error"`
			Response string                   `json:"response"`
			Message  struct{ Content string } `json:"message"`
			Done     bool                     `json:"done"`
			Reason   string                   `json:"done_reason"`
			Count    int                      `json:"eval_count"`
			Duration int64                    `json:"eval_duration"`
		}
		if len(bytes.TrimSpace(scanner.Bytes())) == 0 {
			continue
		}
		if json.Unmarshal(scanner.Bytes(), &chunk) != nil || chunk.Error != "" {
			break
		}
		piece := chunk.Response + chunk.Message.Content
		if piece != "" {
			send(map[string]any{"content": piece})
		}
		if chunk.Done {
			stop := "eos"
			if chunk.Reason == "length" {
				stop = "limit"
			} else if chunk.Reason != "stop" {
				break
			}
			tps := float64(0)
			if chunk.Duration > 0 {
				tps = float64(chunk.Count) / (float64(chunk.Duration) / float64(time.Second))
			}
			send(map[string]any{"stop": true, "stop_type": stop, "tokens_predicted": chunk.Count,
				"timings": map[string]any{"predicted_per_second": tps}})
			return
		}
	}
	if r.Context().Err() == nil {
		send(map[string]any{"error": map[string]string{"message": "Ollama ended the stream before confirming a complete rewrite. Try again"}})
	}
}
