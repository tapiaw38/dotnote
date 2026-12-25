package engine_test

import (
	"dotnote/internal/usecases/library/librarytest"
	"os"
	"path/filepath"
	"testing"

	"dotnote/internal/domain"
)

func addNote(t *testing.T, lib *librarytest.Service, id, notebook, title, body string) float64 {
	t.Helper()
	if err := lib.CreateNote(domain.Note{ID: id, NotebookID: &notebook, Title: title, Body: body, Tags: []string{}, Status: "Active"}); err != nil {
		t.Fatal(err)
	}
	data, err := lib.LoadLibrary()
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range data.Notes {
		if n.ID == id {
			return n.UpdatedAt
		}
	}
	t.Fatal("note not stored")
	return 0
}

func content(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestSyncNoteKeepsUnknownExternalFile(t *testing.T) {
	s, lib, folder, root := setup(t)
	if _, err := s.Enable(folder, root, nil); err != nil {
		t.Fatal(err)
	}
	updated := addNote(t, lib, "spec", root, "Spec", "from dotnote")
	path := filepath.Join(folder, "Spec.md")
	if err := os.WriteFile(path, []byte("external work"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SyncNote("spec", updated, nil); err == nil {
		t.Error("confirmed a sync over an unknown file")
	}
	if got := content(t, path); got != "external work" {
		t.Errorf("external file overwritten: %q", got)
	}
}

func TestPeriodicSyncKeepsDivergentFileSeenFirstTime(t *testing.T) {
	s, lib, folder, root := setup(t)
	if _, err := s.Enable(folder, root, nil); err != nil {
		t.Fatal(err)
	}
	updated := addNote(t, lib, "spec", root, "Spec", "from dotnote")
	path := filepath.Join(folder, "Spec.md")
	if err := os.WriteFile(path, []byte("external work"), 0600); err != nil {
		t.Fatal(err)
	}
	for range 3 {
		if err := s.SyncNow(); err != nil {
			t.Fatal(err)
		}
	}
	if got := content(t, path); got != "external work" {
		t.Errorf("external file overwritten: %q", got)
	}
	if status := s.Status(); status[0].Conflicts != 1 {
		t.Errorf("conflicts=%d", status[0].Conflicts)
	}
	if _, err := s.SyncNote("spec", updated, nil); err == nil {
		t.Error("confirmed a conflicting note")
	}
	if err := os.WriteFile(path, []byte("from dotnote"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := s.SyncNow(); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SyncNote("spec", updated, nil); err != nil || s.Status()[0].Conflicts != 0 {
		t.Errorf("conflict not cleared: %v %d", err, s.Status()[0].Conflicts)
	}
}

func TestSyncNoteRespectsFilterAndTouchesNothingElse(t *testing.T) {
	s, lib, folder, root := setup(t)
	other := "other"
	if err := lib.AddNotebook(domain.Notebook{ID: other, Name: "Other"}); err != nil {
		t.Fatal(err)
	}
	otherFolder := t.TempDir()
	if _, err := s.Enable(folder, root, []string{"Spec.md"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Enable(otherFolder, other, nil); err != nil {
		t.Fatal(err)
	}
	spec := addNote(t, lib, "spec", root, "Spec", "spec")
	excluded := addNote(t, lib, "excluded", root, "Excluded", "excluded")
	addNote(t, lib, "sibling", other, "Sibling", "sibling")
	if _, err := s.SyncNote("excluded", excluded, nil); err == nil {
		t.Fatal("filtered note synchronized")
	}
	if _, err := s.SyncNote("spec", spec, nil); err != nil {
		t.Fatal(err)
	}
	entries, _ := os.ReadDir(folder)
	if len(entries) != 1 || entries[0].Name() != "Spec.md" {
		t.Fatalf("unexpected files %v", entries)
	}
	if entries, _ = os.ReadDir(otherFolder); len(entries) != 0 {
		t.Fatalf("another binding was synchronized: %v", entries)
	}
	for _, binding := range s.Status() {
		if binding.NotebookID == other && len(binding.Files) != 0 {
			t.Fatalf("another binding changed: %v", binding.Files)
		}
	}
}

func TestSyncNoteNeedsExactlyOneBinding(t *testing.T) {
	s, lib, folder, root := setup(t)
	child := "child"
	if err := lib.AddNotebook(domain.Notebook{ID: child, Name: "Child", ParentID: &root}); err != nil {
		t.Fatal(err)
	}
	updated := addNote(t, lib, "spec", child, "Spec", "spec")
	if _, err := s.SyncNote("spec", updated, nil); err == nil {
		t.Fatal("synchronized without a binding")
	}
	if _, err := s.Enable(folder, root, nil); err != nil {
		t.Fatal(err)
	}
	childFolder := t.TempDir()
	if _, err := s.Enable(childFolder, child, nil); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{filepath.Join(folder, "Child", "Spec.md"), filepath.Join(childFolder, "Spec.md")} {
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.SyncNote("spec", updated, nil); err == nil {
		t.Fatal("ambiguous destination accepted")
	}
	if _, err := os.Stat(filepath.Join(childFolder, "Spec.md")); err == nil {
		t.Fatal("ambiguous request wrote a file")
	}
}
