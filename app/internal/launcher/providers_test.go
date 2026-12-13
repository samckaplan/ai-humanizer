package launcher

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestProviderPresetsAndEndpointSafety(t *testing.T) {
	if !isOpenRouterURL("https://OPENROUTER.AI/api/v1") {
		t.Fatal("hostname casing must not bypass free-only enforcement")
	}
	for provider, endpoint := range map[string]string{"openrouter": "https://openrouter.ai/api/v1", "lmstudio": "http://127.0.0.1:1234/v1", "ollama": "http://127.0.0.1:11434/v1"} {
		got, err := providerURL(provider, "")
		if err != nil || got != endpoint {
			t.Errorf("%s: %q %v", provider, got, err)
		}
	}
	for _, endpoint := range []string{"http://openrouter.ai/api/v1", "https://evil.test/api/v1", "https://openrouter.ai.evil.test/api/v1", "https://openrouter.ai:444/api/v1"} {
		if _, err := providerURL("openrouter", endpoint); err == nil {
			t.Errorf("unsafe endpoint accepted: %s", endpoint)
		}
	}
}

func TestSavedCredentialNeverFollowsChangedOrigin(t *testing.T) {
	a, base := testLauncher(t)
	postApp(t, base, "/app/external", `{"enabled":true,"url":"http://127.0.0.1:1234/v1","api_key":"private-owner-key"}`)
	var leaked bool
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		leaked = r.Header.Get("Authorization") != ""
		io.WriteString(w, `{"data":[]}`)
	}))
	defer other.Close()
	postApp(t, base, "/app/external/test", `{"url":"`+other.URL+`"}`)
	if leaked {
		t.Fatal("saved key leaked to changed origin")
	}
	postApp(t, base, "/app/external", `{"enabled":true,"provider":"ollama","url":"`+other.URL+`"}`)
	a.mu.Lock()
	key := a.extKey
	a.mu.Unlock()
	if key != "" {
		t.Fatal("old origin key retained after provider switch")
	}
}

func TestProbeDoesNotFollowCredentialRedirect(t *testing.T) {
	var visited bool
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { visited = true; io.WriteString(w, `{"data":[]}`) }))
	defer target.Close()
	redirect := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, target.URL, 307) }))
	defer redirect.Close()
	_, _, err := probeExternal(t.Context(), redirect.URL, "private-key")
	if err == nil || visited {
		t.Fatal("probe followed redirect")
	}
}

func TestOpenRouterFreeCatalog(t *testing.T) {
	body := `{"data":[{"id":"openrouter/free","pricing":{"prompt":"0","completion":"0"}},{"id":"a:free","pricing":{"prompt":"0","completion":"0","overrides":[{"context_length":128000}]}},{"id":"paid:free","pricing":{"prompt":"0","completion":"0.1"}},{"id":"missing:free"},{"id":"paid","pricing":{"prompt":"1","completion":"1"}}]}`
	ids, err := externalModelIDs([]byte(body), true)
	if err != nil || strings.Join(ids, ",") != "a:free,openrouter/free" {
		t.Fatalf("unverified or paid model included: %v %v", ids, err)
	}
}

type providerRoundTrip func(*http.Request) (*http.Response, error)

func (f providerRoundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestOpenRouterProxyFreeOnlyQuotaAndHeaderIsolation(t *testing.T) {
	old := externalTransport
	defer func() { externalTransport = old }()
	generations := 0
	externalTransport = providerRoundTrip(func(r *http.Request) (*http.Response, error) {
		if r.URL.Scheme != "https" || r.URL.Host != "openrouter.ai" || r.Header.Get("Authorization") != "Bearer owner-test" {
			t.Error("wrong destination or credential")
		}
		if r.URL.Path == "/api/v1/models" {
			return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(`{"data":[{"id":"openrouter/free","pricing":{"prompt":"0","completion":"0"}}]}`))}, nil
		}
		generations++
		if r.Header.Get("Cookie") != "" || r.Header.Get("Origin") != "" {
			t.Error("browser headers forwarded")
		}
		return &http.Response{StatusCode: 429, Header: http.Header{"Retry-After": []string{"60"}}, Body: io.NopCloser(strings.NewReader(`{"error":{"message":"Account daily free quota exhausted"}}`))}, nil
	})
	a, base := testLauncher(t)
	postApp(t, base, "/app/external", `{"provider":"openrouter","enabled":true,"url":"https://openrouter.ai/api/v1","model":"openrouter/free","api_key":"owner-test"}`)
	code, _ := postApp(t, base, "/api/v1/chat/completions", `{"model":"paid-model","messages":[],"stream":true}`)
	if code != 400 || generations != 0 {
		t.Fatal("paid request reached upstream")
	}
	code, _ = postApp(t, base, "/api/v1/chat/completions", `{"model":"openrouter/free","messages":[],"stream":true}`)
	if code != 429 || generations != 1 {
		t.Fatalf("quota must stop after one request: %d %d", code, generations)
	}
	a.mu.Lock()
	model := a.settings.External.Model
	a.mu.Unlock()
	if model != "openrouter/free" {
		t.Fatal("saved preferred model changed")
	}
}

func TestUpdateStatusWithoutDownloadedModels(t *testing.T) {
	u, _ := newTestUpdater(t, "http://127.0.0.1:9", "")
	if u.status(false, nil).Models == nil {
		t.Fatal("empty model list must encode as [] for the external-only UI")
	}
}

func TestLocalProviderPresetsThroughProxy(t *testing.T) {
	for _, provider := range []string{"lmstudio", "ollama"} {
		t.Run(provider, func(t *testing.T) {
			ext := httptest.NewServer(&fakeOpenAI{})
			defer ext.Close()
			_, base := testLauncher(t)
			code, _ := postApp(t, base, "/app/external", `{"enabled":true,"provider":"`+provider+`","url":"`+ext.URL+`/v1","model":"existing-model"}`)
			if code != 200 {
				t.Fatalf("save: %d", code)
			}
			req, _ := http.NewRequest("POST", base+"/api/v1/chat/completions", strings.NewReader(`{"model":"existing-model","messages":[{"role":"user","content":"Draft"}],"stream":true}`))
			req.Header.Set("X-Humanizer", "1")
			res, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer res.Body.Close()
			raw, _ := io.ReadAll(res.Body)
			if res.StatusCode != 200 || !strings.Contains(string(raw), "[DONE]") {
				t.Fatalf("stream failed: %d", res.StatusCode)
			}
		})
	}
}

func TestProviderSettingsSaveFailureIsReported(t *testing.T) {
	a, base := testLauncher(t)
	previous := &ExternalSettings{Enabled: true, Provider: "lmstudio", URL: "http://127.0.0.1:1234/v1", Model: "old-model"}
	a.settings.External = previous
	a.extKey = "previous-owner-key"
	if err := a.saveExternalKey(a.extKey); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(a.settingsPath(), 0700); err != nil {
		t.Fatal(err)
	}
	code, _ := postApp(t, base, "/app/external", `{"enabled":true,"provider":"lmstudio","url":"http://127.0.0.1:1234/v1","model":"new-model","api_key":"replacement-key"}`)
	if code != 500 {
		t.Fatalf("save failure reported as success: %d", code)
	}
	a.mu.Lock()
	model := a.settings.External.Model
	a.mu.Unlock()
	if model != "old-model" {
		t.Fatal("unsaved settings replaced previous working config")
	}
	if a.extKey != "previous-owner-key" || a.loadExternalKey() != "previous-owner-key" {
		t.Fatal("failed save changed the previous credential")
	}
}
