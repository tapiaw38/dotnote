package library_test

import (
	"context"
	"fmt"
	"path/filepath"
	"sync"
	"testing"

	libraryrepo "dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/domain"
)

func openSharedProfile(t *testing.T) (libraryrepo.Repository, libraryrepo.Repository) {
	t.Helper()
	ctx := context.Background()
	profile := t.TempDir()
	notesPath := filepath.Join(profile, "notes.json")
	app, err := libraryrepo.OpenRepository(ctx, profile, notesPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.Close() })
	root := "root"
	seed := &domain.Library{
		Notebooks: []domain.Notebook{{ID: root, Name: "Notes"}},
		Notes: []domain.Note{
			{ID: "kept", NotebookID: &root, Title: "Kept", Tags: []string{}, Status: domain.NoteStatusActive, UpdatedAt: 1},
			{ID: "removed", NotebookID: &root, Title: "Removed", Tags: []string{}, Status: domain.NoteStatusActive, UpdatedAt: 1},
		},
	}
	if err := app.Initialize(ctx, seed); err != nil {
		t.Fatal(err)
	}
	if _, err := app.GetLibrary(ctx); err != nil {
		t.Fatal(err)
	}
	cli, err := libraryrepo.OpenRepository(ctx, profile, notesPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cli.Close() })
	return app, cli
}

func addNoteThrough(t *testing.T, repo libraryrepo.Repository, id string) {
	t.Helper()
	err := repo.UpdateLibrary(context.Background(), func(lib *domain.Library) (bool, error) {
		root := "root"
		lib.Notes = append(lib.Notes, domain.Note{ID: id, NotebookID: &root, Title: id, Tags: []string{}, Status: domain.NoteStatusActive, UpdatedAt: 2})
		return true, nil
	})
	if err != nil {
		t.Fatalf("add %s: %v", id, err)
	}
}

func storedNoteIDs(t *testing.T, repo libraryrepo.Repository) map[string]bool {
	t.Helper()
	lib, err := repo.GetLibrary(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	ids := map[string]bool{}
	for _, note := range lib.Notes {
		ids[note.ID] = true
	}
	return ids
}

func TestUpdateLibraryAcceptsANoteAddedByAnotherConnection(t *testing.T) {
	app, cli := openSharedProfile(t)
	addNoteThrough(t, cli, "from-cli")
	err := app.UpdateLibrary(context.Background(), func(lib *domain.Library) (bool, error) {
		for i := range lib.Notes {
			if lib.Notes[i].ID == "kept" {
				lib.Notes[i].Title = "Kept and edited"
			}
		}
		return true, nil
	})
	if err != nil {
		t.Fatalf("update after another connection added a note: %v", err)
	}
	ids := storedNoteIDs(t, cli)
	if !ids["from-cli"] || !ids["kept"] || !ids["removed"] {
		t.Fatalf("notes after update: %v", ids)
	}
}

func TestUpdateLibraryDeletesOnlyTheNotesTheChangeRemoved(t *testing.T) {
	app, cli := openSharedProfile(t)
	err := app.UpdateLibrary(context.Background(), func(lib *domain.Library) (bool, error) {
		addNoteThrough(t, cli, "added-meanwhile")
		kept := lib.Notes[:0]
		for _, note := range lib.Notes {
			if note.ID != "removed" {
				kept = append(kept, note)
			}
		}
		lib.Notes = kept
		return true, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	ids := storedNoteIDs(t, cli)
	if ids["removed"] {
		t.Fatalf("removed note survived: %v", ids)
	}
	if !ids["added-meanwhile"] || !ids["kept"] {
		t.Fatalf("a note the change never saw was deleted: %v", ids)
	}
}

func TestConcurrentWritersFromTwoConnectionsKeepEveryNote(t *testing.T) {
	app, cli := openSharedProfile(t)
	const perWriter = 15
	var wg sync.WaitGroup
	errs := make(chan error, 4*perWriter)
	for w, repo := range []libraryrepo.Repository{app, app, cli, cli} {
		wg.Add(1)
		go func(w int, repo libraryrepo.Repository) {
			defer wg.Done()
			for i := 0; i < perWriter; i++ {
				id := fmt.Sprintf("w%d-%d", w, i)
				errs <- repo.UpdateLibrary(context.Background(), func(lib *domain.Library) (bool, error) {
					root := "root"
					lib.Notes = append(lib.Notes, domain.Note{ID: id, NotebookID: &root, Title: id, Tags: []string{}, Status: domain.NoteStatusActive, UpdatedAt: 3})
					return true, nil
				})
			}
		}(w, repo)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("concurrent write failed: %v", err)
		}
	}
	ids := storedNoteIDs(t, app)
	for w := 0; w < 4; w++ {
		for i := 0; i < perWriter; i++ {
			if id := fmt.Sprintf("w%d-%d", w, i); !ids[id] {
				t.Errorf("lost %s", id)
			}
		}
	}
}

func TestUpdateLibraryRewritesANoteAnotherConnectionDeleted(t *testing.T) {
	app, cli := openSharedProfile(t)
	var removed domain.Note
	err := cli.UpdateLibrary(context.Background(), func(lib *domain.Library) (bool, error) {
		kept := lib.Notes[:0]
		for _, note := range lib.Notes {
			if note.ID == "removed" {
				removed = note
				continue
			}
			kept = append(kept, note)
		}
		lib.Notes = kept
		return true, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	err = app.UpdateLibrary(context.Background(), func(lib *domain.Library) (bool, error) {
		lib.Notes = append(lib.Notes, removed)
		return true, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if ids := storedNoteIDs(t, cli); !ids["removed"] {
		t.Fatalf("restored note was not written: %v", ids)
	}
}
