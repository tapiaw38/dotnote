package aiassistant_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"dotnote/internal/adapters/datasources/repositories"
	libraryRepo "dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/adapters/integrations"
	"dotnote/internal/adapters/integrations/aiprovider"
	"dotnote/internal/adapters/markdown"
	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	"dotnote/internal/usecases/aiassistant"
	"dotnote/internal/usecases/aiassistant/engine"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fixedConfig struct{ config domain.AIConfig }

func (f *fixedConfig) Load() (domain.AIConfig, error)   { return f.config, nil }
func (f *fixedConfig) Save(value domain.AIConfig) error { f.config = value; return nil }

type fixedKey struct{}

func (fixedKey) Get(string) (string, error) { return "secret-key", nil }
func (fixedKey) Set(string, string) error   { return nil }
func (fixedKey) Delete(string) error        { return nil }

func linkedID(letter string) string {
	return letter + letter + letter + letter + letter + letter + letter + letter + "-1111-4222-8333-444455556666"
}

func linkTo(letter string) string { return "[" + letter + "](dotnote:" + linkedID(letter) + ")" }

func TestSuggestSendsVerifiedLinkedNotes(t *testing.T) {
	note := func(letter, body string, updated float64) domain.Note {
		return domain.Note{ID: linkedID(letter), Title: "Note " + letter, Body: body, Tags: []string{}, Status: domain.NoteStatusActive, UpdatedAt: updated}
	}
	trashed := note("d", "trashed body", 9)
	trashed.DeletedAt = new(float64)
	active := note("a", "intro "+linkTo("a")+" "+linkTo("b")+" "+linkTo("c")+" "+linkTo("d")+" "+linkTo("9")+" `"+linkTo("f")+"`", 1)
	library := domain.Library{Notebooks: []domain.Notebook{}, Notes: []domain.Note{
		active,
		note("b", "body   of\n\nb", 2),
		note("c", "body of c", 3),
		trashed,
		note("e", "body of e "+linkTo("a"), 5),
		note("f", "linked only inside code", 6),
		note("8", "never linked, secret", 7),
		note("7", "body of 7 "+linkTo("a"), 4),
	}}
	b := engine.LinkedNote{Title: "Note b", Excerpt: "body of b"}
	c := engine.LinkedNote{Title: "Note c", Excerpt: "body of c"}
	e := engine.LinkedNote{Title: "Note e", Excerpt: "body of e " + linkTo("a")}
	h := engine.LinkedNote{Title: "Note 7", Excerpt: "body of 7 " + linkTo("a")}
	cases := map[string]struct {
		disabled bool
		noteID   string
		links    []string
		before   string
		want     []engine.LinkedNote
	}{
		"links in the order sent then backlinks": {noteID: active.ID, links: []string{linkedID("c"), linkedID("b")}, want: []engine.LinkedNote{c, b, e}},
		"unlinked, code, trash, self and missing are ignored": {
			noteID: active.ID,
			links:  []string{linkedID("8"), linkedID("f"), linkedID("d"), linkedID("a"), linkedID("9"), "not-an-id"},
			want:   []engine.LinkedNote{e, h},
		},
		"a link typed but not saved yet": {noteID: active.ID, links: []string{linkedID("8")}, before: "new " + linkTo("8"), want: []engine.LinkedNote{{Title: "Note 8", Excerpt: "never linked, secret"}, e, h}},
		"unknown active note":            {noteID: linkedID("0"), links: []string{linkedID("b")}},
		"trashed active note":            {noteID: trashed.ID, links: []string{linkedID("b")}},
		"option off":                     {disabled: true, noteID: active.ID, links: []string{linkedID("b")}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			bodies := make(chan string, 1)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				body, _ := io.ReadAll(r.Body)
				bodies <- string(body)
				_, _ = io.WriteString(w, `{"output":[{"type":"message","content":[{"type":"output_text","text":"{\"insert\":\" ok\"}"}]}]}`)
			}))
			defer server.Close()
			dir := t.TempDir()
			repo, err := libraryRepo.OpenRepository(context.Background(), dir, filepath.Join(dir, "notes.json"))
			require.NoError(t, err)
			defer repo.Close()
			require.NoError(t, repo.Initialize(context.Background(), library.Clone()))
			config := &fixedConfig{config: domain.AIConfig{Active: "openai", Suggestions: true, LinkedContext: !tc.disabled, Providers: []domain.AIProvider{{ID: "openai", Configured: true, Model: "m", FastModel: "f", URL: server.URL + "/v1/responses"}}}}
			service := engine.New(config, fixedKey{}, aiprovider.NewClient(server.Client()))
			factory := appcontext.NewFactory(&repositories.Repositories{Library: repo}, &integrations.Integrations{Renderer: markdown.New()}, appcontext.Config{}, appcontext.WithAI(service))
			before := tc.before
			if before == "" {
				before = "writing"
			}

			output, appErr := aiassistant.NewSuggestUsecase(factory).Execute(context.Background(), aiassistant.SuggestInput{ID: "1", Before: before, NoteID: tc.noteID, Links: tc.links})

			require.Nil(t, appErr)
			assert.Equal(t, " ok", output.Data)
			var request struct {
				Input string `json:"input"`
			}
			var prompt struct {
				LinkedNotes []engine.LinkedNote `json:"linkedNotes"`
			}
			sent := <-bodies
			require.NoError(t, json.Unmarshal([]byte(sent), &request))
			require.NoError(t, json.Unmarshal([]byte(request.Input), &prompt))
			assert.Equal(t, tc.want, prompt.LinkedNotes)
			assert.NotContains(t, sent, "trashed body")
			assert.NotContains(t, sent, "linked only inside code")
		})
	}
}
