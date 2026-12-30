package engine_test

import (
	"os"
	"path/filepath"
	"testing"

	foldersyncstore "dotnote/internal/adapters/datasources/foldersync"
	"dotnote/internal/adapters/datasources/markdownio"
	"dotnote/internal/domain"
	"dotnote/internal/usecases/foldersync/engine"
)

func binding(t *testing.T, s *engine.Service, notebook string) engine.Binding {
	t.Helper()
	for _, b := range s.Status() {
		if b.NotebookID == notebook {
			return b
		}
	}
	t.Fatalf("no binding for %s", notebook)
	return engine.Binding{}
}

func write(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestMissingFolderPausesTheLink(t *testing.T) {
	s, lib, folder, root := setup(t)
	other := "other"
	if err := lib.AddNotebook(domain.Notebook{ID: other, Name: "Other"}); err != nil {
		t.Fatal(err)
	}
	healthy := t.TempDir()
	write(t, filepath.Join(folder, "Plan.md"), "plan")
	write(t, filepath.Join(healthy, "Ok.md"), "ok")
	if _, err := s.Enable(folder, root, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Enable(healthy, other, nil); err != nil {
		t.Fatal(err)
	}
	changes := 0
	s.SetStateListener(func() { changes++ })
	if state := binding(t, s, root).State; state != engine.StateActive {
		t.Fatalf("state %q", state)
	}
	moved := folder + "-moved"
	if err := os.Rename(folder, moved); err != nil {
		t.Fatal(err)
	}
	notes := noteCount(t, lib)
	if err := s.SyncNow(); err == nil {
		t.Fatal("missing folder not reported")
	}
	if binding(t, s, root).State != engine.StateActive || changes != 0 {
		t.Fatal("paused after a single cycle")
	}
	write(t, filepath.Join(healthy, "Ok.md"), "ok edited")
	for range 4 {
		_ = s.SyncNow()
	}
	if binding(t, s, root).State != engine.StatePaused || changes != 1 {
		t.Fatalf("state %q, announced %d times", binding(t, s, root).State, changes)
	}
	if _, err := os.Stat(folder); !os.IsNotExist(err) {
		t.Fatal("the folder was recreated")
	}
	if noteCount(t, lib) != notes {
		t.Fatal("notes changed")
	}
	data, _ := lib.LoadLibrary()
	for _, note := range data.Notes {
		if note.DeletedAt != nil || note.Title == "Ok" && note.Body != "ok edited" {
			t.Fatalf("note %+v", note)
		}
	}
	if binding(t, s, other).State != engine.StateActive {
		t.Fatal("the other link stopped")
	}
}

func TestPausedLinkResumesAtTheSamePath(t *testing.T) {
	profile, folder := t.TempDir(), filepath.Join(t.TempDir(), "notes")
	write(t, filepath.Join(folder, "Plan.md"), "plan")
	_, lib, _, root := setup(t)
	open := func() *engine.Service {
		return engine.New(lib.Repository, markdownio.NewScanner(), foldersyncstore.New(profile), fakeBranchReader{})
	}
	s := open()
	if _, err := s.Enable(folder, root, nil); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(folder, folder+"-away"); err != nil {
		t.Fatal(err)
	}
	syncIgnoringErrors(s, 3)
	data, _ := lib.LoadLibrary()
	if err := lib.UpdateNoteBody(data.Notes[0].ID, "edited while away"); err != nil {
		t.Fatal(err)
	}
	s = open()
	if binding(t, s, root).State != engine.StatePaused {
		t.Fatalf("state after restart %q", binding(t, s, root).State)
	}
	changes := 0
	s.SetStateListener(func() { changes++ })
	syncIgnoringErrors(s, 2)
	if changes != 0 {
		t.Fatal("announced again after restart")
	}
	if err := os.Rename(folder+"-away", folder); err != nil {
		t.Fatal(err)
	}
	syncTimes(t, s, 2)
	b := binding(t, s, root)
	if b.State != engine.StateActive || b.Conflicts != 0 || b.LastError != "" || changes != 1 {
		t.Fatalf("binding %+v announced %d", b, changes)
	}
	if got := content(t, filepath.Join(folder, "Plan.md")); got != "edited while away" || noteCount(t, lib) != 1 {
		t.Fatalf("content %q", got)
	}
}

func syncIgnoringErrors(s *engine.Service, n int) {
	for range n {
		_ = s.SyncNow()
	}
}

func TestEnableAndDisableAnnounceTheState(t *testing.T) {
	s, _, folder, root := setup(t)
	changes := 0
	s.SetStateListener(func() { changes++; _ = s.Status() })
	if _, err := s.Enable(folder, root, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Disable(root); err != nil {
		t.Fatal(err)
	}
	if changes != 2 {
		t.Fatalf("announced %d times", changes)
	}
}
