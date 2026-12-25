package engine

import (
	"dotnote/internal/adapters/integrations/aiprovider"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestSuggestionIncludesActiveNoteContextAndLatestCancellationWins(t *testing.T) {
	requests := make(chan map[string]any, 2)
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		requests <- body
		<-release
		_, _ = io.WriteString(w, `{"output":[{"type":"message","content":[{"type":"output_text","text":"{\"insert\":\" next\"}"}]}]}`)
	}))
	defer server.Close()
	var once sync.Once
	finish := func() { once.Do(func() { close(release) }) }
	defer finish()
	repo := &memoryRepo{cfg: Config{Active: "openai", Suggestions: true, Providers: []Provider{{ID: "openai", Configured: true, Model: "large", FastModel: "fast", URL: server.URL + "/v1/responses"}}}}
	svc := New(repo, &memorySecrets{values: map[string]string{"openai": "secret-key"}}, aiprovider.NewClient(server.Client()))
	svc.config = repo.cfg
	svc.normalize()
	first := make(chan string, 1)
	go func() {
		first <- svc.Suggest(SuggestInput{ID: "old", Title: "Spec", Heading: "## Plan", Before: "Previous paragraph\nCurrent", After: " suffix"})
	}()
	var old map[string]any
	select {
	case old = <-requests:
	case <-time.After(time.Second):
		t.Fatal("old request not sent")
	}
	svc.CancelSuggestion("not-the-current-request")
	second := make(chan string, 1)
	go func() {
		second <- svc.Suggest(SuggestInput{ID: "new", Title: "Spec", Heading: "## Plan", Before: "Latest paragraph\nCurrent", After: " suffix"})
	}()
	select {
	case <-requests:
	case <-time.After(time.Second):
		t.Fatal("latest request was blocked by the old request")
	}
	finish()
	if value := <-first; value != "" {
		t.Fatalf("cancelled suggestion = %q", value)
	}
	if value := <-second; value != " next" {
		t.Fatalf("latest suggestion = %q", value)
	}
	raw, _ := json.Marshal(old)
	if !strings.Contains(string(raw), "Previous paragraph") || !strings.Contains(string(raw), "## Plan") {
		t.Fatalf("active-note context missing: %s", raw)
	}
}

func TestSuggestionRejectsOverFourKiBContext(t *testing.T) {
	svc := New(&memoryRepo{cfg: Config{Active: "openai", Suggestions: true, Providers: []Provider{{ID: "openai", Configured: true}}}}, &memorySecrets{values: map[string]string{"openai": "secret-key"}}, nil)
	svc.normalize()
	if got := svc.Suggest(SuggestInput{Before: "ok", After: strings.Repeat("x", maxSuggestionContext)}); got != "" {
		t.Fatal("oversized context accepted")
	}
}

func TestSuggestionTimeoutReleasesTheRequest(t *testing.T) {
	var calls atomic.Int32
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) == 1 {
			<-release
			return
		}
		_, _ = io.WriteString(w, `{"output":[{"type":"message","content":[{"type":"output_text","text":"{\"insert\":\" next\"}"}]}]}`)
	}))
	defer server.Close()
	defer close(release)
	repo := &memoryRepo{cfg: Config{Active: "openai", Suggestions: true, Providers: []Provider{{ID: "openai", Configured: true, Model: "large", FastModel: "fast", URL: server.URL + "/v1/responses"}}}}
	svc := New(repo, &memorySecrets{values: map[string]string{"openai": "secret-key"}}, aiprovider.NewClient(server.Client()))
	svc.config = repo.cfg
	svc.normalize()
	svc.suggestLimit = 100 * time.Millisecond
	done := make(chan string, 1)
	go func() { done <- svc.Suggest(SuggestInput{ID: "slow", Before: "Current"}) }()
	select {
	case got := <-done:
		if got != "" {
			t.Fatalf("timed out suggestion = %q", got)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("the deadline did not end the request")
	}
	svc.mu.Lock()
	held := svc.suggestCancel != nil || svc.suggestID != ""
	svc.mu.Unlock()
	if held {
		t.Fatal("timed out request still held")
	}
	svc.suggestLimit = 0
	if got := svc.Suggest(SuggestInput{ID: "next", Before: "Current"}); got != " next" {
		t.Fatalf("request after timeout = %q", got)
	}
	if svc.suggestTimeout() != 12*time.Second {
		t.Fatal("default deadline changed")
	}
}
