package engine_test

import (
	"dotnote/internal/usecases/library/librarytest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"dotnote/internal/domain"
	"dotnote/internal/usecases/foldersync/engine"
)

type gone struct {
	t            *testing.T
	s            *engine.Service
	lib          *librarytest.Service
	folder, path string
	note         string
}

func newGone(t *testing.T) *gone {
	t.Helper()
	s, lib, folder, root := setup(t)
	path := filepath.Join(folder, "Plan.md")
	write(t, path, "common")
	write(t, filepath.Join(folder, "Other.md"), "other")
	if _, err := s.Enable(folder, root, nil); err != nil {
		t.Fatal(err)
	}
	f := &gone{t: t, s: s, lib: lib, folder: folder, path: path}
	f.note = f.find("Plan").ID
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	syncTimes(t, s, 3)
	return f
}

func (f *gone) find(title string) domain.Note {
	f.t.Helper()
	data, err := f.lib.LoadLibrary()
	if err != nil {
		f.t.Fatal(err)
	}
	for _, note := range data.Notes {
		if note.Title == title {
			return note
		}
	}
	f.t.Fatalf("no note %q", title)
	return domain.Note{}
}

func (f *gone) state() engine.FileState {
	return binding(f.t, f.s, "root").Files["Plan.md"]
}

func (f *gone) edit(body string) {
	f.t.Helper()
	if err := f.lib.UpdateNoteBody(f.note, body); err != nil {
		f.t.Fatal(err)
	}
	syncTimes(f.t, f.s, 2)
}

func (f *gone) absent(body string) {
	f.t.Helper()
	if _, err := os.Stat(f.path); !os.IsNotExist(err) {
		f.t.Fatal("the file was written")
	}
	if note := f.find("Plan"); note.DeletedAt != nil || note.Body != body || noteCount(f.t, f.lib) != 2 {
		f.t.Fatalf("note %+v", note)
	}
}

func TestNewNoteIsStillWritten(t *testing.T) {
	f := newGone(t)
	addNote(t, f.lib, "new", "root", "Fresh", "fresh")
	syncTimes(t, f.s, 2)
	if content(t, filepath.Join(f.folder, "Fresh.md")) != "fresh" {
		t.Fatal("not written")
	}
}

func TestMissingFileIsMarkedAndResumes(t *testing.T) {
	f := newGone(t)
	f.absent("common")
	if !f.state().Missing || binding(t, f.s, "root").State != engine.StateActive {
		t.Fatalf("state %+v", f.state())
	}
	write(t, f.path, "common")
	syncTimes(t, f.s, 2)
	if f.state().Missing || binding(t, f.s, "root").Conflicts != 0 || f.find("Plan").Body != "common" {
		t.Fatalf("state %+v", f.state())
	}
}

func TestMissingFileReturningChangedReachesAnUneditedNote(t *testing.T) {
	f := newGone(t)
	write(t, f.path, "changed outside")
	syncTimes(t, f.s, 2)
	if f.find("Plan").Body != "changed outside" || binding(t, f.s, "root").Conflicts != 0 {
		t.Fatal("not imported")
	}
}

func TestEditWhileMissingIsWrittenWhenTheSameFileReturns(t *testing.T) {
	f := newGone(t)
	f.edit("edited in dotnote")
	f.absent("edited in dotnote")
	write(t, f.path, "common")
	syncTimes(t, f.s, 2)
	if content(t, f.path) != "edited in dotnote" || f.state().Missing || binding(t, f.s, "root").Conflicts != 0 {
		t.Fatalf("content %q", content(t, f.path))
	}
}

func TestEditWhileMissingConflictsWithAChangedFile(t *testing.T) {
	f := newGone(t)
	f.edit("edited in dotnote")
	write(t, f.path, "changed outside")
	syncTimes(t, f.s, 3)
	if content(t, f.path) != "changed outside" || f.find("Plan").Body != "edited in dotnote" || binding(t, f.s, "root").Conflicts != 1 || f.state().Missing {
		t.Fatalf("state %+v", f.state())
	}
}

func TestRetitledNoteWithAMissingFileIsNotWritten(t *testing.T) {
	f := newGone(t)
	if err := f.lib.UpdateNote(f.note, "Renamed", "common"); err != nil {
		t.Fatal(err)
	}
	syncTimes(t, f.s, 2)
	if _, err := os.Stat(filepath.Join(f.folder, "Renamed.md")); !os.IsNotExist(err) || !f.state().Missing {
		t.Fatal("written under the new title")
	}
}

func TestMissingFileKeepsItsPath(t *testing.T) {
	f := newGone(t)
	addNote(t, f.lib, "twin", "root", "Plan", "twin")
	syncTimes(t, f.s, 2)
	if _, err := os.Stat(f.path); !os.IsNotExist(err) || f.state().NoteID != f.note || !f.state().Missing {
		t.Fatalf("state %+v", f.state())
	}
}

func TestTrashedNoteWithAMissingFileIsNotReported(t *testing.T) {
	f := newGone(t)
	if err := f.lib.TrashNote(f.note); err != nil {
		t.Fatal(err)
	}
	syncTimes(t, f.s, 2)
	if f.state().Missing {
		t.Fatal("reported")
	}
}

func TestMissingFileIsAnnouncedAndSurvivesARestart(t *testing.T) {
	s, _, folder, root := setup(t)
	write(t, filepath.Join(folder, "Plan.md"), "plan")
	if _, err := s.Enable(folder, root, nil); err != nil {
		t.Fatal(err)
	}
	changes := 0
	s.SetStateListener(func() { changes++ })
	if err := os.Remove(filepath.Join(folder, "Plan.md")); err != nil {
		t.Fatal(err)
	}
	syncTimes(t, s, 3)
	write(t, filepath.Join(folder, "Plan.md"), "plan")
	syncTimes(t, s, 3)
	if changes != 2 {
		t.Fatalf("announced %d times", changes)
	}
}

func TestRecreateFile(t *testing.T) {
	f := newGone(t)
	f.edit("edited in dotnote")
	bindings, err := f.s.RecreateFile("root", f.note)
	if err != nil {
		t.Fatal(err)
	}
	if content(t, f.path) != "edited in dotnote" || bindings[0].Files["Plan.md"].Missing {
		t.Fatal("not recreated")
	}
	write(t, f.path, "changed outside")
	syncTimes(t, f.s, 2)
	if f.find("Plan").Body != "changed outside" || binding(t, f.s, "root").Conflicts != 0 {
		t.Fatal("common version not renewed")
	}
	if _, err := f.s.RecreateFile("root", f.note); err == nil {
		t.Fatal("recreated a present file")
	}
}

func TestRecreateNeverReplacesAReturnedFile(t *testing.T) {
	f := newGone(t)
	write(t, f.path, "back")
	if _, err := f.s.RecreateFile("root", f.note); err == nil || content(t, f.path) != "back" {
		t.Fatalf("replaced: %v", err)
	}
}

func TestSkipNote(t *testing.T) {
	f := newGone(t)
	if _, err := f.s.SkipNote("root", f.note); err != nil {
		t.Fatal(err)
	}
	f.edit("edited in dotnote")
	f.absent("edited in dotnote")
	write(t, f.path, "changed outside")
	syncTimes(t, f.s, 3)
	if content(t, f.path) != "changed outside" || f.find("Plan").Body != "edited in dotnote" || noteCount(t, f.lib) != 2 || binding(t, f.s, "root").Conflicts != 0 {
		t.Fatal("still synchronized")
	}
	note := f.find("Plan")
	if _, err := f.s.SyncNote(f.note, note.UpdatedAt, nil); err == nil || !strings.Contains(err.Error(), "stopped synchronizing") {
		t.Fatalf("sync_note: %v", err)
	}
	write(t, filepath.Join(f.folder, "Other.md"), "other changed")
	syncTimes(t, f.s, 2)
	if f.find("Other").Body != "other changed" {
		t.Fatal("other note stopped")
	}
}

func TestSkipUnlistedFile(t *testing.T) {
	s, lib, folder, root := setup(t)
	if _, err := s.Enable(folder, root, nil); err != nil {
		t.Fatal(err)
	}
	addNote(t, lib, "n", root, ".draft", "one")
	syncTimes(t, s, 1)
	path := filepath.Join(folder, ".draft.md")
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	syncTimes(t, s, 2)
	if _, err := s.SkipNote(root, "n"); err != nil {
		t.Fatal(err)
	}
	write(t, path, "mine")
	if err := lib.UpdateNoteBody("n", "two"); err != nil {
		t.Fatal(err)
	}
	syncTimes(t, s, 3)
	if content(t, path) != "mine" || noteCount(t, lib) != 1 {
		t.Fatal("still synchronized")
	}
}

func TestMissingFileWithAFileFilter(t *testing.T) {
	s, lib, folder, root := setup(t)
	path := filepath.Join(folder, "tasks.md")
	write(t, path, "tasks")
	if _, err := s.Enable(folder, root, []string{"tasks.md"}); err != nil {
		t.Fatal(err)
	}
	data, _ := lib.LoadLibrary()
	id := data.Notes[0].ID
	if err := lib.UpdateNote(id, "My tasks", "tasks"); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	syncTimes(t, s, 2)
	if b := binding(t, s, root); !b.Files["tasks.md"].Missing || strings.Join(b.Only, ",") != "tasks.md" {
		t.Fatalf("binding %+v", b)
	}
	data, _ = lib.LoadLibrary()
	if _, err := s.SyncNote(id, data.Notes[0].UpdatedAt, nil); err == nil || !strings.Contains(err.Error(), "Volver a crear el archivo") {
		t.Fatalf("sync_note: %v", err)
	}
	if _, err := s.SkipNote(root, id); err != nil {
		t.Fatal(err)
	}
	write(t, path, "back")
	syncTimes(t, s, 2)
	if content(t, path) != "back" || noteCount(t, lib) != 1 {
		t.Fatal("still synchronized")
	}
}

func TestSyncNoteOnAMissingFile(t *testing.T) {
	f := newGone(t)
	f.edit("edited in dotnote")
	note := f.find("Plan")
	_, err := f.s.SyncNote(f.note, note.UpdatedAt, nil)
	if err == nil || !strings.Contains(err.Error(), "Volver a crear el archivo") || strings.Contains(err.Error(), f.folder) {
		t.Fatalf("error %v", err)
	}
	f.absent("edited in dotnote")
}

func TestRelinkKeepsSkippedNotes(t *testing.T) {
	f := newGone(t)
	if _, err := f.s.SkipNote("root", f.note); err != nil {
		t.Fatal(err)
	}
	next := f.folder + "-moved"
	if err := os.Rename(f.folder, next); err != nil {
		t.Fatal(err)
	}
	result, err := f.s.Relink(engine.RelinkRequest{NotebookID: "root", Folder: next}, nil)
	if err != nil || result.Imported != 0 {
		t.Fatalf("%+v %v", result, err)
	}
	syncTimes(t, f.s, 2)
	if _, err := os.Stat(filepath.Join(next, "Plan.md")); !os.IsNotExist(err) || !binding(t, f.s, "root").Files["Plan.md"].Skip {
		t.Fatal("synchronized again")
	}
}
