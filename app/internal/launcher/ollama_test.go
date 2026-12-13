package launcher

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestOllamaCapacityUsesModelMetadataAndRAM(t *testing.T) {
	info := map[string]any{"general.architecture": "qwen3", "qwen3.context_length": float64(65536),
		"qwen3.block_count": float64(36), "qwen3.attention.head_count_kv": float64(8),
		"qwen3.attention.key_length": float64(128), "qwen3.attention.value_length": float64(128)}
	low := ollamaCapacity(8*gib, 2500000000, info)
	high := ollamaCapacity(96*gib, 2500000000, info)
	if low <= 0 || low >= high || high != 65536 {
		t.Fatalf("context for 8 GB = %d, for 96 GB = %d", low, high)
	}
	if got := ollamaCapacity(8*gib, 7625000000, info); got != 0 {
		t.Fatalf("oversized weights received context %d", got)
	}
}

func TestOllamaOnlyRoutesSendOneCompleteDraft(t *testing.T) {
	model := ollamaPresets[0].ID
	draft := strings.Repeat("The build was approved on December 13.\n\n", 230)
	type captured struct {
		Messages []struct{ Content string }
		Options  map[string]float64
		Truncate *bool
		Shift    *bool
	}
	generations := make(chan captured, 4)
	fixture := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/status":
			fmt.Fprint(w, `{"cloud":{"disabled":true}}`)
		case "/api/tags":
			fmt.Fprintf(w, `{"models":[{"name":%q,"size":2500000000},{"name":"gemma4","size":100000},{"name":%q,"size":10,"remote_host":"https://example.invalid"}]}`, model, ollamaPresets[1].ID)
		case "/api/show":
			fmt.Fprint(w, `{"model_info":{"general.architecture":"qwen3","qwen3.context_length":65536}}`)
		case "/api/chat":
			var data captured
			if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
				t.Error(err)
			}
			generations <- data
			fmt.Fprintln(w, `{"message":{"thinking":"hidden","content":"Rewritten draft."},"done":false}`)
			if len(generations) == 1 {
				fmt.Fprintln(w, `{"done":true,"done_reason":"stop","eval_count":12,"eval_duration":1000000000}`)
			}
		default:
			t.Errorf("unexpected Ollama route %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer fixture.Close()
	u, _ := url.Parse(fixture.URL)
	t.Setenv("HUMANIZER_OLLAMA_PORT", u.Port())
	a := &App{opts: Options{OllamaOnly: true}, port: 9871, dataDir: t.TempDir(), sys: SysInfo{RAMBytes: 96 * gib}}
	h := a.handler()
	request := func(method, path, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "http://127.0.0.1:9871"+path, strings.NewReader(body))
		r.Header.Set("X-Humanizer", "1")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	for _, path := range []string{"/app/external", "/app/external/test", "/app/setup", "/api/v1/chat/completions", "/app/update"} {
		if w := request("POST", path, "{}"); w.Code < 400 {
			t.Fatalf("legacy route available: %s (%d)", path, w.Code)
		}
	}
	if w := request("POST", "/app/ollama/select", `{"model":"gemma4"}`); w.Code != 400 {
		t.Fatalf("generic model accepted: %d %s", w.Code, w.Body)
	}
	if w := request("POST", "/app/ollama/select", fmt.Sprintf(`{"model":%q}`, ollamaPresets[1].ID)); w.Code != 400 {
		t.Fatalf("remote model accepted: %d %s", w.Code, w.Body)
	}
	if w := request("POST", "/app/ollama/select", fmt.Sprintf(`{"model":%q}`, model)); w.Code != 200 {
		t.Fatalf("selection failed: %d %s", w.Code, w.Body)
	}
	body, _ := json.Marshal(map[string]any{"model": model, "draft": draft, "context": 16384, "output": 4096})
	first := request("POST", "/api/completion", string(body))
	if first.Code != 200 || !strings.Contains(first.Body.String(), `"stop_type":"eos"`) || strings.Contains(first.Body.String(), "hidden") {
		t.Fatalf("bad SSE %d %s", first.Code, first.Body)
	}
	second := request("POST", "/api/completion", string(body))
	if !strings.Contains(second.Body.String(), "before confirming") || strings.Contains(second.Body.String(), `"stop_type"`) {
		t.Fatalf("early EOF counted as completed: %s", second.Body)
	}
	for i := 0; i < 2; i++ {
		req := <-generations
		if len(req.Messages) != 2 || req.Messages[1].Content != draft || req.Options["num_ctx"] != 16384 ||
			req.Truncate == nil || *req.Truncate || req.Shift == nil || *req.Shift {
			t.Fatalf("request did not deliver the complete draft and explicit context: %+v", req.Options)
		}
	}
}

func TestOllamaRejectsCloudBeforeListingModels(t *testing.T) {
	fixture := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/status" {
			t.Errorf("cloud-enabled server received unexpected request %s", r.URL.Path)
		}
		io.WriteString(w, `{"cloud":{"disabled":false}}`)
	}))
	defer fixture.Close()
	u, _ := url.Parse(fixture.URL)
	t.Setenv("HUMANIZER_OLLAMA_PORT", u.Port())
	if _, err := ollamaCatalog(t.Context()); err == nil {
		t.Fatal("cloud-enabled server accepted")
	}
}
