package engine

import (
	"context"
	"dotnote/internal/adapters/integrations/aiprovider"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

type memoryRepo struct{ cfg Config }

func (r *memoryRepo) Load() (Config, error) { return r.cfg, nil }
func (r *memoryRepo) Save(c Config) error   { r.cfg = c; return nil }

type memorySecrets struct {
	mu     sync.Mutex
	values map[string]string
	fail   bool
}

func (m *memorySecrets) Get(id string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	v, ok := m.values[id]
	if !ok {
		return "", errors.New("missing")
	}
	return v, nil
}
func (m *memorySecrets) Set(id, v string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.fail {
		return errors.New("keyring unavailable")
	}
	if m.values == nil {
		m.values = map[string]string{}
	}
	m.values[id] = v
	return nil
}
func (m *memorySecrets) Delete(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.values, id)
	return nil
}
func setup(server *httptest.Server) *Service {
	client := server.Client()
	return New(&memoryRepo{}, &memorySecrets{}, aiprovider.NewClient(client))
}
func TestAnthropicTestAndOpenAIRewriteSendOnlyRequestPayload(t *testing.T) {
	var mu sync.Mutex
	seen := []map[string]any{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/messages" {
			if r.Header.Get("x-api-key") != "anthropic-secret" {
				t.Errorf("anthropic key header missing")
			}
			var b map[string]any
			_ = jsonNewDecoder(r.Body, &b)
			mu.Lock()
			seen = append(seen, b)
			mu.Unlock()
			_, _ = io.WriteString(w, `{"content":[{"type":"text","text":"OK"}]}`)
			return
		}
		if r.Header.Get("Authorization") != "Bearer openai-secret" {
			t.Errorf("bearer missing")
		}
		var b map[string]any
		_ = jsonNewDecoder(r.Body, &b)
		if b["store"] != false {
			t.Errorf("response was not disabled storage")
		}
		mu.Lock()
		seen = append(seen, b)
		mu.Unlock()
		_, _ = io.WriteString(w, `{"output":[{"type":"message","content":[{"type":"output_text","text":"rewritten"}]}]}`)
	}))
	defer server.Close()
	svc := setup(server)
	secret := svc.secrets.(*memorySecrets)
	secret.Set("anthropic", "anthropic-secret")
	secret.Set("openai", "openai-secret")
	repo := svc.repo.(*memoryRepo)
	repo.cfg = Config{Active: "openai", Providers: []Provider{{ID: "anthropic", Configured: true, Model: "claude-x", URL: server.URL + "/v1/messages"}, {ID: "openai", Configured: true, Model: "gpt-x", URL: server.URL + "/v1/responses"}}}
	svc.config = repo.cfg
	svc.normalize()
	if err := svc.Test(context.Background(), "anthropic"); err != nil {
		t.Fatal(err)
	}
	out, err := svc.Rewrite(context.Background(), RewriteInput{Provider: "openai", Instruction: "Translate", Selection: "only selection"})
	if err != nil || out != "rewritten" {
		t.Fatalf("rewrite=%q err=%v", out, err)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(seen) != 2 || seen[0]["messages"] == nil || seen[1]["input"] == nil {
		t.Fatalf("requests=%v", seen)
	}
	serialized, _ := jsonMarshal(seen[1]["input"])
	if !strings.Contains(string(serialized), "only selection") || strings.Contains(string(serialized), "other note content") {
		t.Fatalf("payload=%s", serialized)
	}
}
func TestSaveUsesKeyringAndCustomAuth(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("api-key") != "custom-secret" {
			t.Errorf("api-key auth missing")
		}
		_, _ = io.WriteString(w, `{"choices":[{"message":{"content":"OK"}}]}`)
	}))
	defer server.Close()
	repo := &memoryRepo{}
	secrets := &memorySecrets{fail: true}
	svc := New(repo, secrets, aiprovider.NewClient(server.Client()))
	if _, err := svc.Save(SaveInput{Provider: "openai", Model: "gpt", Key: "secret-key-123"}); err == nil || strings.Contains(err.Error(), "secret-key") {
		t.Fatalf("keyring error=%v", err)
	}
	if len(repo.cfg.Providers) != 0 {
		t.Fatal("persisted config despite keyring failure")
	}
	secrets.fail = false
	state, err := svc.Save(SaveInput{Provider: "__new__", Name: "Sim", URL: server.URL + "/v1/chat/completions", Auth: "api-key", Model: "sim-model", Key: "custom-secret"})
	if err != nil {
		t.Fatal(err)
	}
	if state.Active == "" || !state.Providers[2].Custom || strings.Contains(mustJSON(state), "custom-secret") {
		t.Fatalf("unsafe state %+v", state)
	}
	if err = svc.Test(context.Background(), state.Active); err != nil {
		t.Fatal(err)
	}
}
func TestSuggestionsOptInLineOnlyAndCancelable(t *testing.T) {
	started := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		close(started)
		<-r.Context().Done()
	}))
	defer server.Close()
	repo := &memoryRepo{}
	secrets := &memorySecrets{values: map[string]string{"openai": "secret-key"}}
	svc := New(repo, secrets, aiprovider.NewClient(server.Client()))
	repo.cfg = Config{Active: "openai", Providers: []Provider{{ID: "openai", Configured: true, Model: "gpt", FastModel: "fast", URL: server.URL + "/v1/responses"}}}
	svc.config = repo.cfg
	svc.normalize()
	if _, err := svc.SetSuggestions(true); err != nil {
		t.Fatal(err)
	}
	done := make(chan string, 1)
	go func() { done <- svc.Suggest(SuggestInput{Before: "Only current", After: " line"}) }()
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("request did not start")
	}
	svc.CancelSuggestion()
	select {
	case value := <-done:
		if value != "" {
			t.Fatalf("canceled suggestion %q", value)
		}
	case <-time.After(time.Second):
		t.Fatal("suggestion was not canceled")
	}
	if got := svc.Suggest(SuggestInput{Before: strings.Repeat("x", maxSuggestionContext+1)}); got != "" {
		t.Fatal("oversized context accepted")
	}
}
func TestSuggestionUsesFastModelAndOnlyCurrentLine(t *testing.T) {
	var model, prompt string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		model, _ = body["model"].(string)
		prompt, _ = body["input"].(string)
		_, _ = io.WriteString(w, `{"output":[{"type":"message","content":[{"type":"output_text","text":"{\"insert\":\" next\"}"}]}]}`)
	}))
	defer server.Close()
	repo := &memoryRepo{cfg: Config{Active: "openai", Suggestions: true, Providers: []Provider{{ID: "openai", Configured: true, Model: "large-model", FastModel: "fast-model", URL: server.URL + "/v1/responses"}}}}
	svc := New(repo, &memorySecrets{values: map[string]string{"openai": "secret-key"}}, aiprovider.NewClient(server.Client()))
	svc.config = repo.cfg
	svc.normalize()
	if got := svc.Suggest(SuggestInput{Before: "current", After: " line"}); got != " next" {
		t.Fatalf("suggestion=%q", got)
	}
	if model != "fast-model" || !strings.Contains(prompt, `"before":"current"`) || strings.Contains(prompt, "other note") {
		t.Fatalf("model=%q prompt=%q", model, prompt)
	}
}

func TestSafeErrorsNeverReturnProviderBodyOrKey(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(401)
		_, _ = io.WriteString(w, "echo secret-key")
	}))
	defer server.Close()
	repo := &memoryRepo{cfg: Config{Active: "openai", Providers: []Provider{{ID: "openai", Configured: true, Model: "gpt", URL: server.URL + "/v1/responses"}}}}
	svc := New(repo, &memorySecrets{values: map[string]string{"openai": "secret-key"}}, aiprovider.NewClient(server.Client()))
	svc.config = repo.cfg
	svc.normalize()
	err := svc.Test(context.Background(), "openai")
	if err == nil || strings.Contains(err.Error(), "secret-key") {
		t.Fatalf("unsafe error %v", err)
	}
}
func jsonNewDecoder(r io.Reader, v any) error { return json.NewDecoder(r).Decode(v) }
func jsonMarshal(v any) ([]byte, error)       { return json.Marshal(v) }
func mustJSON(v any) string                   { b, _ := json.Marshal(v); return string(b) }

func TestImportedProviderAwaitsKeyThenBecomesActive(t *testing.T) {
	repo := &memoryRepo{cfg: Config{Pending: "custom-x", PendingSuggestions: true, Providers: []Provider{{ID: "custom-x", Name: "Azure OpenAI", URL: "https://example.invalid/v1/chat/completions", Auth: "api-key", Custom: true, Model: "m-model", FastModel: "m-fast"}}}}
	s := New(repo, &memorySecrets{}, aiprovider.NewClient(nil))
	st := s.Get()
	if st.Active != "" || st.Pending != "custom-x" || len(st.Providers) != 3 {
		t.Fatalf("state=%+v", st)
	}
	if _, err := s.Save(SaveInput{Provider: "custom-x", Model: "m-model"}); err == nil {
		t.Fatal("expected key required")
	}
	st, err := s.Save(SaveInput{Provider: "custom-x", Model: "m-model", Key: "fake-test-key-123"})
	if err != nil || st.Active != "custom-x" || !st.Suggestions || st.Pending != "" || repo.cfg.Pending != "" {
		t.Fatalf("state=%+v err=%v", st, err)
	}
}
