package publish_test

import (
	"context"
	"dotnote/internal/adapters/datasources/repositories"
	libraryrepo "dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/adapters/datasources/templates"
	"dotnote/internal/adapters/integrations"
	"dotnote/internal/adapters/integrations/github"
	"dotnote/internal/adapters/integrations/keyring"
	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	"dotnote/internal/usecases/library"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"dotnote/internal/usecases/library/librarytest"
	"dotnote/internal/usecases/publish"
)

type memSecrets struct {
	mu     sync.Mutex
	values map[string]string
}

func (m *memSecrets) Get(k string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	v, ok := m.values[k]
	if !ok {
		return "", os.ErrNotExist
	}
	return v, nil
}
func (m *memSecrets) Set(k, v string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.values[k] = v
	return nil
}
func (m *memSecrets) Delete(k string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.values, k)
	return nil
}

type publisher struct{ usecases publish.Usecases }

func newPublisher(store libraryrepo.Repository, secrets keyring.Secrets, client github.Client) publisher {
	factory := appcontext.NewFactory(
		&repositories.Repositories{Library: store},
		&integrations.Integrations{GitHub: client, GitHubSecrets: secrets},
		appcontext.Config{},
	)
	return publisher{usecases: publish.NewUsecases(factory)}
}

func (p publisher) State() publish.StateOutputData {
	output, err := p.usecases.GetState.Execute(context.Background(), publish.GetStateInput{})
	if err != nil {
		panic(err)
	}
	return output.Data
}

func (p publisher) Connect(token string) (publish.StateOutputData, error) {
	output, err := p.usecases.Connect.Execute(context.Background(), publish.ConnectInput{Token: token})
	if err != nil {
		return publish.StateOutputData{}, err
	}
	return output.Data, nil
}

func (p publisher) Publish(ctx context.Context, noteID, html string) (library.NoteOutputData, error) {
	output, err := p.usecases.Publish.Execute(ctx, publish.PublishInput{NoteID: noteID, HTML: html})
	if err != nil {
		return library.NoteOutputData{}, err
	}
	return output.Data, nil
}

func (p publisher) Unpublish(ctx context.Context, noteID string) (library.NoteOutputData, error) {
	output, err := p.usecases.Unpublish.Execute(ctx, publish.UnpublishInput{NoteID: noteID})
	if err != nil {
		return library.NoteOutputData{}, err
	}
	return output.Data, nil
}

func TestPublishUpdateUnpublishAndTokenStaysLocal(t *testing.T) {
	const token = "ghp_secret_token_1234567890"
	var mu sync.Mutex
	methods := []string{}
	auth := []string{}
	var bodies []map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		methods = append(methods, r.Method+" "+r.URL.Path)
		auth = append(auth, r.Header.Get("Authorization"))
		raw, _ := io.ReadAll(r.Body)
		if len(raw) > 0 {
			var body map[string]any
			_ = json.Unmarshal(raw, &body)
			bodies = append(bodies, body)
		}
		mu.Unlock()
		switch r.Method {
		case http.MethodPost:
			_, _ = w.Write([]byte(`{"id":"gist123","html_url":"https://gist.github.com/gist123","files":{"dotnote.html":{"raw_url":"https://gist.githubusercontent.com/u/gist123/raw/x/dotnote.html"}}}`))
		case http.MethodPatch:
			_, _ = w.Write([]byte(`{"id":"gist123","html_url":"https://gist.github.com/gist123","files":{"dotnote.html":{"raw_url":"https://gist.githubusercontent.com/u/gist123/raw/y/dotnote.html"}}}`))
		case http.MethodDelete:
			w.WriteHeader(http.StatusNoContent)
		}
	}))
	defer server.Close()

	profile := t.TempDir()
	store := librarytest.OpenStore(t, profile)
	_ = store.Initialize(context.Background(), templates.StarterLibrary())
	lib := librarytest.New(store)
	loaded, _ := lib.LoadLibrary()
	note := loaded.Notes[0]
	note.Origin = &domain.NoteOrigin{Client: "origin-agent-marker", Project: "origin-project-marker", Branch: "origin-branch-marker", Commit: "origin-commit-marker", At: 42}
	loaded.Notes[0] = note
	if err := store.SaveLibrary(context.Background(), loaded); err != nil {
		t.Fatal(err)
	}
	secrets := &memSecrets{values: map[string]string{}}
	svc := newPublisher(store, secrets, github.NewClient(server.Client(), server.URL))
	if svc.State().Configured {
		t.Fatal("configured without token")
	}
	if _, err := svc.Publish(context.Background(), note.ID, "<h1>x</h1>"); err == nil {
		t.Fatal("publish succeeded without token")
	}
	state, err := svc.Connect(token)
	if err != nil || !state.Configured {
		t.Fatalf("connect state=%+v err=%v", state, err)
	}
	updated, err := svc.Publish(context.Background(), note.ID, "<html><body>Hello</body></html>")
	if err != nil {
		t.Fatal(err)
	}
	if updated.Published == nil || updated.Published.GistID != "gist123" || !strings.Contains(updated.Published.URL, "htmlpreview.github.io") {
		t.Fatalf("published = %+v", updated.Published)
	}
	filepath.Walk(profile, func(path string, info os.FileInfo, err error) error {
		if err == nil && !info.IsDir() {
			data, _ := os.ReadFile(path)
			if strings.Contains(string(data), token) {
				t.Fatalf("token leaked into %s", path)
			}
		}
		return nil
	})
	_, err = svc.Publish(context.Background(), note.ID, "<html>Updated</html>")
	if err != nil {
		t.Fatal(err)
	}
	_, err = svc.Unpublish(context.Background(), note.ID)
	if err != nil {
		t.Fatal(err)
	}
	final, _ := lib.LoadLibrary()
	for _, n := range final.Notes {
		if n.ID == note.ID && n.Published != nil {
			t.Fatalf("published not cleared: %+v", n.Published)
		}
	}
	mu.Lock()
	defer mu.Unlock()
	if strings.Join(methods, "|") != "POST /gists|PATCH /gists/gist123|DELETE /gists/gist123" {
		t.Fatalf("methods = %v", methods)
	}
	encodedBodies, err := json.Marshal(bodies)
	if err != nil {
		t.Fatalf("gist payload: %s, %v", encodedBodies, err)
	}
	for _, marker := range []string{"origin-agent-marker", "origin-project-marker", "origin-branch-marker", "origin-commit-marker"} {
		if strings.Contains(string(encodedBodies), marker) {
			t.Fatalf("gist exposed %q: %s", marker, encodedBodies)
		}
	}
	for _, value := range auth {
		if value != "Bearer "+token {
			t.Fatalf("auth header = %q", value)
		}
	}
	if len(bodies) < 2 || bodies[0]["public"] != false {
		t.Fatalf("payloads = %+v", bodies)
	}
	files, _ := bodies[0]["files"].(map[string]any)
	if files["dotnote.html"] == nil || files["dotnote.md"] == nil {
		t.Fatalf("gist files = %+v", files)
	}
}
