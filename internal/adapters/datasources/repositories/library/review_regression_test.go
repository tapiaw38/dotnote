package library_test

import (
	"context"
	"database/sql"
	libraryrepo "dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/usecases/library"
	"dotnote/internal/usecases/library/librarytest"
	"os"
	"path/filepath"
	"testing"

	"dotnote/internal/adapters/datasources/templates"
	"dotnote/internal/domain"
	"dotnote/internal/platform/search"
)

func TestSameNamedNotebookMoveAndArchivedJSON(t *testing.T) {
	p := t.TempDir()
	legacy := filepath.Join(p, "notes.json")
	r, err := openTest(p, legacy)
	if err != nil {
		t.Fatal(err)
	}
	a, b := "a", "b"
	if err := r.Save(&domain.Library{Notebooks: []domain.Notebook{{ID: a, Name: "Work"}, {ID: b, Name: "Work"}}, Notes: []domain.Note{{ID: "n", NotebookID: &a, Title: "N", Status: "Active", Tags: []string{}}}}); err != nil {
		t.Fatal(err)
	}
	if err := librarytest.New(r.Repo).MoveNote("n", &b); err != nil {
		t.Fatal(err)
	}
	r.Close()
	if err := os.Mkdir(legacy, 0700); err != nil {
		t.Fatal(err)
	}
	r, err = openTest(p, legacy)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	lib, err := r.Load()
	if err != nil {
		t.Fatal(err)
	}
	if got := lib.Notes[0].NotebookID; got == nil || *got != b {
		t.Fatalf("wrong notebook: %v", got)
	}
}

func TestMissingMigratedDBDoesNotReimportArchivedJSON(t *testing.T) {
	p := t.TempDir()
	legacy := filepath.Join(p, "notes.json")
	if err := os.WriteFile(legacy, []byte(`{"notebooks":[],"notes":[]}`), 0600); err != nil {
		t.Fatal(err)
	}
	r, err := openTest(p, legacy)
	if err != nil {
		t.Fatal(err)
	}
	path := r.DBPath()
	r.Close()
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if r, err := openTest(p, legacy); err == nil {
		r.Close()
		t.Fatal("missing canonical database silently reimported legacy data")
	}
}

func TestEditorSaveKeepsRevisionsAndUpdatesFTS(t *testing.T) {
	p := t.TempDir()
	r, err := openTest(p, filepath.Join(p, "notes.json"))
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if err := r.Save(&domain.Library{Notebooks: []domain.Notebook{}, Notes: []domain.Note{{ID: "n", Title: "N", Body: "oldtext", Status: "Active", Tags: []string{}}}}); err != nil {
		t.Fatal(err)
	}
	if err := librarytest.New(r.Repo).UpdateNoteBody("n", "newtext"); err != nil {
		t.Fatal(err)
	}
	for query, want := range map[string]int{"oldtext": 0, "newtext": 1} {
		notes, err := r.Search(search.Options{Search: query})
		if err != nil || len(notes) != want {
			t.Fatalf("search %q: %d notes, %v", query, len(notes), err)
		}
	}
	lib, err := r.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(lib.Notes[0].Revisions) != 1 || lib.Notes[0].Revisions[0].Body != "oldtext" {
		t.Fatal("previous body not saved as revision")
	}
}

func TestRestorePreparesCandidateBeforeReplacingActiveDB(t *testing.T) {
	p := t.TempDir()
	r, err := openTest(p, filepath.Join(p, "notes.json"))
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if err := r.Initialize(templates.StarterLibrary()); err != nil {
		t.Fatal(err)
	}
	raw, err := r.SnapshotBytes()
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "candidate.sqlite")
	if err := os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`ALTER TABLE notes DROP COLUMN body_len`)
	db.Close()
	if err != nil {
		t.Fatal(err)
	}
	raw, err = os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := libraryrepo.ValidateSnapshotBytes(context.Background(), raw); err != nil {
		t.Fatalf("candidate should pass basic validation: %v", err)
	}
	if err := r.RestoreSnapshotBytes(raw); err == nil {
		t.Fatal("invalid candidate was restored")
	}
	lib, err := r.Load()
	if err != nil || len(lib.Notes) == 0 {
		t.Fatalf("active repository unusable: %v", err)
	}
	if err := librarytest.New(r.Repo).UpdateNoteBody(lib.Notes[0].ID, "still writable"); err != nil {
		t.Fatal(err)
	}
}

func TestManualOrderPersistsAndKeepsHiddenNotesInPlace(t *testing.T) {
	p := t.TempDir()
	open := func() (*testRepo, *librarytest.Service) {
		r, err := openTest(p, filepath.Join(p, "notes.json"))
		if err != nil {
			t.Fatal(err)
		}
		s := librarytest.New(r.Repo)
		return r, s
	}
	r, s := open()
	lib := &domain.Library{Notebooks: []domain.Notebook{{ID: "x", Name: "X"}, {ID: "y", Name: "Y"}, {ID: "z", Name: "Z"}}}
	for i, id := range []string{"a", "b", "c", "d"} {
		created := float64(100 - i)
		lib.Notes = append(lib.Notes, domain.Note{ID: id, Title: id, Status: "Active", Tags: []string{}, CreatedAt: &created, UpdatedAt: created})
	}
	if err := r.Save(lib); err != nil {
		t.Fatal(err)
	}
	if err := s.ReorderNotes([]string{"d", "a", "c"}); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"z", "x", "z"} {
		target := "y"
		if _, err := s.ReorderNotebook(id, nil, &target, nil); err != nil {
			t.Fatal(err)
		}
	}
	r.Close()
	r, s = open()
	defer r.Close()
	order := func() string {
		notes, err := s.SearchNotes(library.SearchNotesInput{Order: "manual"})
		if err != nil {
			t.Fatal(err)
		}
		ids := ""
		for _, n := range notes {
			ids += n.ID
		}
		return ids
	}
	if got := order(); got != "dbac" {
		t.Fatalf("manual order = %q", got)
	}
	created := 1.0
	if err := s.CreateNote(domain.Note{ID: "new", Title: "new", Status: "Active", Tags: []string{}, CreatedAt: &created, UpdatedAt: 1}); err != nil {
		t.Fatal(err)
	}
	if got := order(); got != "newdbac" {
		t.Fatalf("new note not on top: %q", got)
	}
	if err := s.ReorderNotes([]string{"d", "d"}); err == nil {
		t.Fatal("duplicate accepted")
	}
	saved, err := r.Load()
	if err != nil {
		t.Fatal(err)
	}
	position := map[string]float64{}
	for _, b := range saved.Notebooks {
		if b.Order == nil {
			t.Fatalf("notebook %s has no order", b.ID)
		}
		position[b.ID] = *b.Order
	}
	if !(position["x"] < position["z"] && position["z"] < position["y"]) {
		t.Fatalf("notebook order = %v", position)
	}
}
