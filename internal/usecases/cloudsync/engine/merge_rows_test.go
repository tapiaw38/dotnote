package engine_test

import (
	"context"
	"testing"

	"dotnote/internal/domain"
)

func TestMergeTableThroughSync(t *testing.T) {
	_, items := profiles(t, 2)
	addNote(t, items[0].repo, "tags", "Tags", "body", nil)
	addNote(t, items[0].repo, "title", "Title", "body", nil)
	addNote(t, items[0].repo, "trash", "Trash", "body", nil)
	syncAll(t, items...)
	update := func(repoProfile *profile, id string, edit func(*domain.Note)) {
		err := repoProfile.repo.UpdateLibrary(context.Background(), func(lib *domain.Library) (bool, error) {
			edit(lib.NoteByID(id))
			return true, nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	update(items[0], "tags", func(note *domain.Note) { note.Tags = []string{"local"} })
	update(items[1], "tags", func(note *domain.Note) { note.Tags = []string{"remote"} })
	update(items[0], "title", func(note *domain.Note) { note.Title = "Local" })
	update(items[1], "title", func(note *domain.Note) { note.Title = "Remote" })
	update(items[0], "trash", func(note *domain.Note) { note.Body = "edited" })
	update(items[1], "trash", func(note *domain.Note) { at := 4.0; note.DeletedAt = &at })
	items[0].sync(t)
	items[1].sync(t)
	items[0].sync(t)
	items[1].sync(t)
	sameLibraries(t, items...)
	lib := libraryOf(t, items[0].repo)
	tags := lib.NoteByID("tags")
	if tags == nil || len(tags.Tags) != 2 {
		t.Fatalf("tags %+v", tags)
	}
	title := lib.NoteByID("title").Title
	if title != "Local" && title != "Remote" {
		t.Fatal(title)
	}
	trash := lib.NoteByID("trash")
	if trash == nil || trash.DeletedAt != nil || trash.Body != "edited" {
		t.Fatalf("trash %+v", trash)
	}
	copies := 0
	for _, note := range lib.Notes {
		if note.ConflictCopy {
			copies++
		}
	}
	if copies == 0 {
		t.Fatal("title conflict copy missing")
	}
}
