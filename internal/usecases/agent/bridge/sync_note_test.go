package bridge

import (
	"testing"

	"dotnote/internal/domain"
)

type syncLibrary struct{ lib *domain.Library }

func (l *syncLibrary) Load() (*domain.Library, error)              { copy := *l.lib; return &copy, nil }
func (l *syncLibrary) Update(fn func(*domain.Library) error) error { return fn(l.lib) }

type fakeSync struct {
	calls int
	allow bool
}

func (f *fakeSync) SyncNote(id string, updated float64, authorize func() bool) (string, error) {
	f.calls++
	f.allow = authorize()
	if !f.allow {
		return "", errTestRevoked
	}
	return "Spec.md", nil
}

var errTestRevoked = &testError{"revoked"}

type testError struct{ s string }

func (e *testError) Error() string { return e.s }

func TestSyncNoteRequiresSharedScopeAndFreshVersion(t *testing.T) {
	book := "book"
	lib := &syncLibrary{lib: &domain.Library{
		Notebooks: []domain.Notebook{{ID: book, Name: "Shared"}},
		Notes:     []domain.Note{{ID: "a0000000-0000-4000-8000-000000000001", NotebookID: &book, Title: "Spec", Body: "body", Status: "Active", UpdatedAt: 5}},
	}}
	svc := New(lib, &syncSettings{}, "")
	syncer := &fakeSync{}
	svc.SetNoteSynchronizer(syncer)
	state, err := svc.Configure(true, []string{book}, true, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(state.Books) == 0 {
		t.Fatal("not enabled")
	}
	session := svc.NewSession()
	_, err = svc.Dispatch(session, "hello", map[string]any{"name": "agent"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = svc.Dispatch(session, "sync_note", map[string]any{"noteId": "a0000000-0000-4000-8000-000000000001", "version": "fake"})
	if err == nil || syncer.calls != 0 {
		t.Fatal("accepted without read version")
	}
	read, err := svc.Dispatch(session, "read_note", map[string]any{"noteId": "dotnote:a0000000-0000-4000-8000-000000000001"})
	if err != nil {
		t.Fatal(err)
	}
	version := read.(map[string]any)["version"].(string)
	out, err := svc.Dispatch(session, "sync_note", map[string]any{"noteId": "a0000000-0000-4000-8000-000000000001", "version": version})
	if err != nil || out.(map[string]any)["relativePath"] != "Spec.md" || !syncer.allow {
		t.Fatalf("sync failed: %v %v", out, err)
	}
	lib.lib.Notes[0].Body = "changed"
	_, err = svc.Dispatch(session, "sync_note", map[string]any{"noteId": "a0000000-0000-4000-8000-000000000001", "version": version})
	if err == nil {
		t.Fatal("stale version accepted")
	}
	_, _ = svc.Configure(false, nil, false, nil)
	_, err = svc.Dispatch(session, "sync_note", map[string]any{"noteId": "a0000000-0000-4000-8000-000000000001", "version": version})
	if err == nil {
		t.Fatal("revoked scope accepted")
	}
}

type syncSettings struct{ v Settings }

func (s *syncSettings) Load() (Settings, error) { return s.v, nil }
func (s *syncSettings) Save(v Settings) error   { s.v = v; return nil }
