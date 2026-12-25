package engine

import (
	"dotnote/internal/adapters/integrations/aiprovider"
	"io"
	"net/http"
	"net/http/httptest"
	"sort"
	"testing"
	"time"
)

func TestSuggestionMetrics(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(35 * time.Millisecond)
		_, _ = io.WriteString(w, `{"output":[{"type":"message","content":[{"type":"output_text","text":"{\"insert\":\" next\"}"}]}]}`)
	}))
	defer server.Close()
	repo := &memoryRepo{cfg: Config{Active: "openai", Suggestions: true, Providers: []Provider{{ID: "openai", Configured: true, Model: "large", FastModel: "fast", URL: server.URL + "/v1/responses"}}}}
	svc := New(repo, &memorySecrets{values: map[string]string{"openai": "secret-key"}}, aiprovider.NewClient(server.Client()))
	svc.config = repo.cfg
	svc.normalize()
	const n = 30
	samples := make([]time.Duration, 0, n)
	for i := 0; i < n; i++ {
		start := time.Now()
		_ = svc.Suggest(SuggestInput{ID: "metric", Title: "Plan", Heading: "## Pasos", Before: "Verificar que la base", After: ""})
		samples = append(samples, time.Since(start))
	}
	sort.Slice(samples, func(i, j int) bool { return samples[i] < samples[j] })
	t.Logf("n=%d median=%v p95=%v", n, samples[n/2], samples[n*95/100])
	started := make(chan struct{}, 2)
	block := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started <- struct{}{}
		select {
		case <-r.Context().Done():
		case <-time.After(300 * time.Millisecond):
			_, _ = io.WriteString(w, `{"output":[{"type":"message","content":[{"type":"output_text","text":"{\"insert\":\"\"}"}]}]}`)
		}
	}))
	defer block.Close()
	repo2 := &memoryRepo{cfg: Config{Active: "openai", Suggestions: true, Providers: []Provider{{ID: "openai", Configured: true, Model: "large", FastModel: "fast", URL: block.URL + "/v1/responses"}}}}
	svc2 := New(repo2, &memorySecrets{values: map[string]string{"openai": "secret-key"}}, aiprovider.NewClient(block.Client()))
	svc2.config = repo2.cfg
	svc2.normalize()
	firstDone := make(chan struct{})
	go func() { _ = svc2.Suggest(SuggestInput{ID: "old", Before: "Current", After: ""}); close(firstDone) }()
	<-started
	secondDone := make(chan struct{})
	go func() { _ = svc2.Suggest(SuggestInput{ID: "new", Before: "Current", After: ""}); close(secondDone) }()
	select {
	case <-started:
		t.Log("cancellation=superseded in-flight request")
	case <-time.After(2 * time.Second):
		t.Fatal("latest request was not started after cancellation")
	}
	svc2.CancelSuggestion("new")
	select {
	case <-firstDone:
	case <-time.After(2 * time.Second):
		t.Fatal("old request was not canceled")
	}
	select {
	case <-secondDone:
	case <-time.After(2 * time.Second):
		t.Fatal("latest request was not canceled")
	}
}
