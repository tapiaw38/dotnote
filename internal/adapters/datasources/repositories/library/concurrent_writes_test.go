package library_test

import (
	"context"
	"fmt"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"

	libraryrepo "dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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

func TestUpdateLibraryKeepsWhatAnotherConnectionWritesMeanwhile(t *testing.T) {
	ctx := context.Background()
	app, cli := openSharedProfile(t)
	var renameErr error
	renamed := make(chan struct{})
	require.NoError(t, app.UpdateLibrary(ctx, func(lib *domain.Library) (bool, error) {
		started := make(chan struct{})
		go func() {
			defer close(renamed)
			close(started)
			renameErr = cli.UpdateLibrary(ctx, func(lib *domain.Library) (bool, error) {
				lib.NoteByID("kept").Title = "Renamed meanwhile"
				lib.Notebooks = append(lib.Notebooks, domain.Notebook{ID: "meanwhile", Name: "Meanwhile"})
				return true, nil
			})
		}()
		<-started
		select {
		case <-renamed:
			t.Errorf("another connection wrote inside the update: %v", renameErr)
		case <-time.After(100 * time.Millisecond):
		}
		lib.Notes = slices.DeleteFunc(lib.Notes, func(note domain.Note) bool { return note.ID == "removed" })
		return true, nil
	}))
	select {
	case <-renamed:
		require.NoError(t, renameErr)
	case <-time.After(10 * time.Second):
		t.Fatal("the other connection did not finish after the update")
	}

	lib, err := app.GetLibrary(ctx)
	require.NoError(t, err)
	assert.Nil(t, lib.NoteByID("removed"))
	assert.Equal(t, "Renamed meanwhile", lib.NoteByID("kept").Title)
	assert.True(t, lib.HasNotebook("meanwhile"))
	assert.True(t, lib.HasNotebook("root"))
}

func TestConcurrentWritersFromTwoConnectionsKeepEveryNotebook(t *testing.T) {
	const perWriter = 15
	app, cli := openSharedProfile(t)
	var wait sync.WaitGroup
	for writer, repo := range []libraryrepo.Repository{app, cli} {
		wait.Go(func() {
			for i := range perWriter {
				id := fmt.Sprintf("w%d-%d", writer, i)
				assert.NoError(t, repo.UpdateLibrary(context.Background(), func(lib *domain.Library) (bool, error) {
					lib.Notebooks = append(lib.Notebooks, domain.Notebook{ID: id, Name: id})
					lib.Notes = append(lib.Notes, domain.Note{ID: id, NotebookID: &id, Title: id, Tags: []string{}, Status: domain.NoteStatusActive, UpdatedAt: 3})
					return true, nil
				}))
			}
		})
	}
	wait.Wait()

	lib, err := app.GetLibrary(context.Background())
	require.NoError(t, err)
	assert.Len(t, lib.Notebooks, 1+2*perWriter)
	assert.Len(t, lib.Notes, 2+2*perWriter)
}

func TestSaveLibraryReplacesWhatAnotherConnectionChanged(t *testing.T) {
	ctx := context.Background()
	app, cli := openSharedProfile(t)
	wanted, err := app.GetLibrary(ctx)
	require.NoError(t, err)
	require.NoError(t, cli.UpdateLibrary(ctx, func(lib *domain.Library) (bool, error) {
		lib.Notes = slices.DeleteFunc(lib.Notes, func(note domain.Note) bool { return note.ID == "removed" })
		return true, nil
	}))
	addNoteThrough(t, cli, "unwanted")

	require.NoError(t, app.SaveLibrary(ctx, wanted))

	assert.Equal(t, map[string]bool{"kept": true, "removed": true}, storedNoteIDs(t, cli))
}

func TestUpdateLibraryRewritesOnlyTheNotesItChanged(t *testing.T) {
	ctx := context.Background()
	app, _ := openSharedProfile(t)
	order, created, deleted, pinned, template := 2.5, 1.25, 7.0, true, "template"
	require.NoError(t, app.UpdateLibrary(ctx, func(lib *domain.Library) (bool, error) {
		note := lib.NoteByID("removed")
		note.Body, note.Tags = "ñandú 😀", []string{"Uno", "dos"}
		note.Order, note.CreatedAt, note.DeletedAt = &order, &created, &deleted
		note.Pinned, note.AgentUnread, note.SourceTemplateID = &pinned, &pinned, &template
		note.Published = &domain.Published{GistID: "gist", URL: "https://example.com"}
		note.Revisions = []domain.Revision{{Title: "Old", Body: "é", UpdatedAt: 1.5, SavedAt: 2}}
		return true, nil
	}))
	db := libraryrepo.Database(app)
	_, err := db.Exec(`CREATE TABLE rewritten (id TEXT); CREATE TRIGGER record_rewrite AFTER DELETE ON notes BEGIN INSERT INTO rewritten VALUES(OLD.id); END`)
	require.NoError(t, err)

	require.NoError(t, app.UpdateLibrary(ctx, func(lib *domain.Library) (bool, error) {
		lib.NoteByID("kept").Title = "Edited"
		return true, nil
	}))

	var rewritten string
	require.NoError(t, db.QueryRow(`SELECT group_concat(id) FROM rewritten`).Scan(&rewritten))
	assert.Equal(t, "kept", rewritten)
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
