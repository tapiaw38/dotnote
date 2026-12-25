package library_test

import (
	"context"
	"path/filepath"
	"testing"

	libraryrepo "dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/domain"
	"dotnote/internal/usecases/library"
	"dotnote/internal/usecases/library/librarytest"
)

func TestSaveNoteEditMergesOrKeepsBoth(t *testing.T) {
	old := library.NoteText{Title: "Title", Body: "base"}
	for name, c := range map[string]struct {
		external, edit, want library.NoteText
		copied               bool
	}{
		"nobody else":      {old, library.NoteText{Title: "Title", Body: "mine"}, library.NoteText{Title: "Title", Body: "mine"}, false},
		"different fields": {library.NoteText{Title: "Title", Body: "agent"}, library.NoteText{Title: "Mine", Body: "base"}, library.NoteText{Title: "Mine", Body: "agent"}, false},
		"same text":        {library.NoteText{Title: "Title", Body: "same"}, library.NoteText{Title: "Title", Body: "same"}, library.NoteText{Title: "Title", Body: "same"}, false},
		"both bodies":      {library.NoteText{Title: "Title", Body: "agent"}, library.NoteText{Title: "Title", Body: "mine"}, library.NoteText{Title: "Title", Body: "agent"}, true},
		"both titles":      {library.NoteText{Title: "Agent", Body: "base"}, library.NoteText{Title: "Mine", Body: "base"}, library.NoteText{Title: "Agent", Body: "base"}, true},
	} {
		for _, store := range []string{"memory", "sqlite"} {
			t.Run(name+" "+store, func(t *testing.T) {
				var repo libraryrepo.Repository = &librarytest.Memory{Library: &domain.Library{}}
				if store == "sqlite" {
					profile := t.TempDir()
					repo = librarytest.OpenSQLite(t, profile, filepath.Join(profile, "notes.json"))
				}
				book := "book"
				if err := repo.SaveLibrary(context.Background(), &domain.Library{Notebooks: []domain.Notebook{{ID: book, Name: "Book"}}, Notes: []domain.Note{{ID: "n", NotebookID: &book, Title: old.Title, Body: old.Body, Tags: []string{}, Status: "Active", UpdatedAt: 1}}}); err != nil {
					t.Fatal(err)
				}
				lib := librarytest.New(repo)
				if c.external != old {
					if err := lib.UpdateNote("n", c.external.Title, c.external.Body); err != nil {
						t.Fatal(err)
					}
				}
				copied, err := lib.SaveNoteEdit("n", old, c.edit)
				if err != nil {
					t.Fatal(err)
				}
				data, err := lib.LoadLibrary()
				if err != nil {
					t.Fatal(err)
				}
				notes := map[string]library.NoteText{}
				for _, note := range data.Notes {
					notes[note.ID] = library.NoteText{Title: note.Title, Body: note.Body}
				}
				if notes["n"] != c.want || (copied != nil) != c.copied {
					t.Fatalf("note %+v copy %+v", notes["n"], copied)
				}
				if c.copied {
					marked := func() bool {
						note, err := librarytest.New(repo).LoadNote(copied.ID)
						if err != nil {
							t.Fatal(err)
						}
						return note.ConflictCopy
					}
					if !marked() {
						t.Fatal("copy not marked")
					}
					if err := lib.UpdateNote(copied.ID, "Renamed", "x"); err != nil || !marked() {
						t.Fatal("renaming removed the mark", err)
					}
					if _, err := lib.BulkUpdate([]string{copied.ID}, library.BulkOperation{Kind: "move"}); err != nil || marked() {
						t.Fatal("a move keeps the mark", err)
					}
					if err := lib.UpdateNote(copied.ID, c.edit.Title+" (conflicted copy)", c.edit.Body); err != nil {
						t.Fatal(err)
					}
				}
				if c.copied && (len(notes) != 2 || notes[copied.ID] != (library.NoteText{Title: c.edit.Title + " (conflicted copy)", Body: c.edit.Body})) {
					t.Fatalf("notes %+v", notes)
				}
			})
		}
	}
}
