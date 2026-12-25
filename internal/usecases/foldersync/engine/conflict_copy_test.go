package engine_test

import (
	"os"
	"path/filepath"
	"testing"

	"dotnote/internal/domain"
	"dotnote/internal/usecases/foldersync/engine"
	"dotnote/internal/usecases/library"
)

func TestConflictCopyIsNotExported(t *testing.T) {
	s, lib, folder, root := setup(t)
	child := "child"
	if err := lib.AddNotebook(domain.Notebook{ID: child, Name: "Child", ParentID: &root}); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(folder, "Plan.md"), "base")
	if _, err := s.Enable(folder, root, nil); err != nil {
		t.Fatal(err)
	}
	data, _ := lib.LoadLibrary()
	id := data.Notes[0].ID
	if err := lib.UpdateNoteBody(id, "agent"); err != nil {
		t.Fatal(err)
	}
	copied, err := lib.SaveNoteEdit(id, library.NoteText{Title: "Plan", Body: "base"}, library.NoteText{Title: "Plan", Body: "mine"})
	if err != nil || copied == nil {
		t.Fatal(err)
	}
	onlyPlan := func() {
		t.Helper()
		syncTimes(t, s, 2)
		entries, err := os.ReadDir(folder)
		if err != nil || len(entries) != 1 || entries[0].Name() != "Plan.md" {
			t.Fatalf("folder %v %v", entries, err)
		}
	}
	onlyPlan()
	if err := lib.UpdateNote(copied.ID, "Renamed", "mine, edited"); err != nil {
		t.Fatal(err)
	}
	onlyPlan()
	note, err := lib.LoadNote(copied.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.SyncNote(copied.ID, note.UpdatedAt, nil); err == nil {
		t.Fatal("synchronized by request")
	}
	if _, err := s.Disable(root); err != nil {
		t.Fatal(err)
	}
	preview, err := s.CheckLink(engine.LinkRequest{Folder: folder, NotebookID: root})
	if err == nil && preview.Exports != 0 {
		t.Fatalf("preview %+v", preview)
	}
	if _, err := s.Enable(folder, root, nil); err != nil {
		t.Fatal(err)
	}
	onlyPlan()
	if err := lib.MoveNote(copied.ID, &root); err != nil {
		t.Fatal(err)
	}
	onlyPlan()
	if err := lib.MoveNote(copied.ID, &child); err != nil {
		t.Fatal(err)
	}
	syncTimes(t, s, 2)
	if content(t, filepath.Join(folder, "Child", "Renamed.md")) != "mine, edited" {
		t.Fatal("a moved copy is a normal note")
	}
}
