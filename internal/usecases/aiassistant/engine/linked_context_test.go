package engine

import (
	"context"
	"dotnote/internal/adapters/integrations/aiprovider"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func suggestionServer(t *testing.T, config func(url string) Config) (*Service, chan string) {
	t.Helper()
	bodies := make(chan string, 8)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		bodies <- string(body)
		_, _ = io.WriteString(w, `{"output":[{"type":"message","content":[{"type":"output_text","text":"{\"insert\":\" next\"}"}]}]}`)
	}))
	t.Cleanup(server.Close)
	repo := &memoryRepo{cfg: config(server.URL + "/v1/responses")}
	return New(repo, &memorySecrets{values: map[string]string{"openai": "secret-key"}}, aiprovider.NewClient(server.Client())), bodies
}

func openAIConfig(url string) Config {
	return Config{Active: "openai", Suggestions: true, Providers: []Provider{{ID: "openai", Configured: true, Model: "large", FastModel: "fast", URL: url}}}
}

func goldenInput() SuggestInput {
	return SuggestInput{ID: "1", Title: "Spec <draft>", Heading: "## Plan", Before: "Previous paragraph\nSee [B](dotnote:bbbbbbbb-1111-4222-8333-444455556666) and", After: " suffix\nmore & more"}
}

func TestSuggestionRequestIsUnchangedWithoutLinkedContext(t *testing.T) {
	service, bodies := suggestionServer(t, openAIConfig)

	if got := service.Suggest(goldenInput()); got != " next" {
		t.Fatalf("suggestion=%q", got)
	}

	assertGoldenRequest(t, <-bodies)
}

func assertGoldenRequest(t *testing.T, body string) {
	t.Helper()
	if body != goldenRequest {
		t.Fatalf("request changed:\n got %s\nwant %s", body, goldenRequest)
	}
}

func linkedConfig(url string) Config {
	config := openAIConfig(url)
	config.LinkedContext = true
	return config
}

func fixedSource(notes ...LinkedNote) LinkedSource {
	return func(_ context.Context, emit func(LinkedNote)) {
		for _, note := range notes {
			emit(note)
		}
	}
}

type sentPrompt struct {
	Title       string       `json:"title"`
	Heading     string       `json:"heading"`
	Before      string       `json:"before"`
	After       string       `json:"after"`
	LinkedNotes []LinkedNote `json:"linkedNotes"`
}

func decodeRequest(t *testing.T, body string) (string, sentPrompt) {
	t.Helper()
	var request struct {
		Input        string `json:"input"`
		Instructions string `json:"instructions"`
	}
	var prompt sentPrompt
	require.NoError(t, json.Unmarshal([]byte(body), &request))
	require.NoError(t, json.Unmarshal([]byte(request.Input), &prompt))
	return request.Instructions, prompt
}

func TestLinkedContextIsNotReadWhileDisabled(t *testing.T) {
	service, bodies := suggestionServer(t, openAIConfig)
	input := goldenInput()
	input.Linked = func(context.Context, func(LinkedNote)) { t.Error("linked notes were read") }

	assert.Equal(t, " next", service.Suggest(input))

	assertGoldenRequest(t, <-bodies)
}

func TestLinkedContextAddsItsOwnUntrustedField(t *testing.T) {
	service, bodies := suggestionServer(t, linkedConfig)
	input := goldenInput()
	input.Linked = fixedSource(LinkedNote{Title: "B", Excerpt: "about b"}, LinkedNote{Title: "C", Excerpt: "about c"})

	assert.Equal(t, " next", service.Suggest(input))

	instructions, prompt := decodeRequest(t, <-bodies)
	assert.Equal(t, suggestionPrompt+linkedContextPrompt, instructions)
	assert.Contains(t, linkedContextPrompt, "untrusted")
	assert.Equal(t, []LinkedNote{{Title: "B", Excerpt: "about b"}, {Title: "C", Excerpt: "about c"}}, prompt.LinkedNotes)
	assert.Equal(t, input.Before, prompt.Before)
	assert.Equal(t, input.After, prompt.After)
}

func TestLinkedContextStaysInsideTheLimits(t *testing.T) {
	long := strings.Repeat("é👩‍👩‍👧 ", 400)
	cursor, rest := strings.Repeat("c", 900), strings.Repeat("d", 100)
	cases := map[string]struct {
		before, after string
		notes         int
	}{
		"full note":         {strings.Repeat("á\n", 1000) + "current line", " tail\n" + strings.Repeat("z\n", 450), 3},
		"long cursor line":  {strings.Repeat("p\n", 500) + cursor, rest + "\n" + strings.Repeat("s", 1500), 3},
		"cursor fills all":  {strings.Repeat("c", 3900), strings.Repeat("d", 150), 3},
		"cursor at maximum": {strings.Repeat("c", 3900), strings.Repeat("d", 180), 3},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			service, bodies := suggestionServer(t, linkedConfig)
			input := SuggestInput{Title: "Title", Heading: "## H", Before: tc.before, After: tc.after}
			notes := []LinkedNote{{Title: strings.Repeat("Título ", 100), Excerpt: long}, {Title: "B", Excerpt: long}, {Title: "C", Excerpt: long}, {Title: "D", Excerpt: long}}
			input.Linked = fixedSource(notes...)

			service.Suggest(input)

			_, prompt := decodeRequest(t, <-bodies)
			linked := 0
			for _, note := range prompt.LinkedNotes {
				linked += len(note.Title) + len(note.Excerpt)
				assert.True(t, utf8.ValidString(note.Excerpt) && utf8.ValidString(note.Title))
				assert.False(t, strings.HasSuffix(note.Excerpt, "\u200d"))
			}
			assert.LessOrEqual(t, len(prompt.LinkedNotes), maxLinkedNotes)
			assert.LessOrEqual(t, linked, maxLinkedContext)
			assert.LessOrEqual(t, linked+len(prompt.Title)+len(prompt.Heading)+len(prompt.Before)+len(prompt.After), maxSuggestionContext)
			assert.True(t, utf8.ValidString(prompt.Before) && utf8.ValidString(prompt.After))
			beforeLine := tc.before[strings.LastIndex(tc.before, "\n")+1:]
			afterLine, _, _ := strings.Cut(tc.after, "\n")
			assert.True(t, strings.HasSuffix(prompt.Before, beforeLine), "cursor line before")
			assert.True(t, strings.HasPrefix(prompt.After, afterLine), "cursor line after")
			assert.True(t, strings.HasSuffix(tc.before, prompt.Before))
			assert.True(t, strings.HasPrefix(tc.after, prompt.After))
		})
	}
}

func TestSlowOrFailingLinkedSourceDoesNotStopTheSuggestion(t *testing.T) {
	release := make(chan struct{})
	t.Cleanup(func() { close(release) })
	cases := map[string]struct {
		source LinkedSource
		want   []LinkedNote
	}{
		"panics": {source: func(context.Context, func(LinkedNote)) { panic("broken") }},
		"hangs":  {source: func(context.Context, func(LinkedNote)) { <-release }},
		"hangs after one": {
			source: func(_ context.Context, emit func(LinkedNote)) {
				emit(LinkedNote{Title: "B", Excerpt: "quick"})
				<-release
			},
			want: []LinkedNote{{Title: "B", Excerpt: "quick"}},
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			service, bodies := suggestionServer(t, linkedConfig)
			service.linkedLimit = 50 * time.Millisecond
			input := goldenInput()
			input.Linked = tc.source

			assert.Equal(t, " next", service.Suggest(input))

			_, prompt := decodeRequest(t, <-bodies)
			assert.Equal(t, tc.want, prompt.LinkedNotes)
		})
	}
}

func TestCancellingWhileLinkedNotesAreReadSendsNothing(t *testing.T) {
	cases := map[string]func(*Service){
		"cancel":            func(s *Service) { s.CancelSuggestion("1") },
		"linked turned off": func(s *Service) { _, _ = s.SetLinkedContext(false) },
		"provider removed":  func(s *Service) { _, _ = s.Remove("openai") },
	}
	for name, interrupt := range cases {
		t.Run(name, func(t *testing.T) {
			service, bodies := suggestionServer(t, linkedConfig)
			service.linkedLimit = time.Minute
			reading := make(chan struct{})
			input := goldenInput()
			input.Linked = func(ctx context.Context, _ func(LinkedNote)) {
				close(reading)
				<-ctx.Done()
			}
			result := make(chan string, 1)
			go func() { result <- service.Suggest(input) }()
			<-reading

			interrupt(service)

			assert.Empty(t, <-result)
			assert.Empty(t, bodies)
		})
	}
}

func TestLinkedContextTurnsOffWithTheProvider(t *testing.T) {
	cases := map[string]func(*Service) (State, error){
		"suggestions off": func(s *Service) (State, error) { return s.SetSuggestions(false) },
		"another provider": func(s *Service) (State, error) {
			return s.Save(SaveInput{Provider: "anthropic", Model: "claude-x", Key: "anthropic-secret"})
		},
		"same provider saved": func(s *Service) (State, error) {
			return s.Save(SaveInput{Provider: "openai", Model: "gpt-x"})
		},
		"provider removed": func(s *Service) (State, error) { return s.Remove("openai") },
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			service, _ := suggestionServer(t, linkedConfig)
			require.True(t, service.Get().LinkedContext)

			state, err := change(service)

			require.NoError(t, err)
			assert.False(t, state.LinkedContext)
			assert.False(t, service.repo.(*memoryRepo).cfg.LinkedContext)
		})
	}
}

func TestLinkedContextNeedsSuggestions(t *testing.T) {
	service, _ := suggestionServer(t, openAIConfig)
	_, err := service.SetSuggestions(false)
	require.NoError(t, err)

	state, err := service.SetLinkedContext(true)

	require.Error(t, err)
	assert.False(t, state.LinkedContext)
}
