package library_test

import (
	"context"
	"strconv"
	"testing"
	"time"

	libraryrepo "dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const slowUpdateLimit = 3 * time.Second

func startSlowUpdate(t *testing.T, repo libraryrepo.Repository) func() error {
	t.Helper()
	entered, release, done := make(chan struct{}), make(chan struct{}), make(chan error, 1)
	go func() {
		done <- repo.UpdateLibrary(context.Background(), func(lib *domain.Library) (bool, error) {
			lib.NoteByID("kept").Title = "Changed slowly"
			lib.Notebooks = append(lib.Notebooks, domain.Notebook{ID: "slow", Name: "Slow"})
			close(entered)
			<-release
			return true, nil
		})
	}()
	finished := false
	finish := func() error {
		if finished {
			return nil
		}
		finished = true
		close(release)
		select {
		case err := <-done:
			return err
		case <-time.After(slowUpdateLimit):
			return context.DeadlineExceeded
		}
	}
	t.Cleanup(func() { _ = finish() })
	select {
	case <-entered:
	case <-time.After(slowUpdateLimit):
		t.Fatal("the update did not start")
	}
	return finish
}

func finishesInTime(t *testing.T, operation func() error) {
	t.Helper()
	done := make(chan error, 1)
	go func() { done <- operation() }()
	select {
	case err := <-done:
		require.NoError(t, err)
	case <-time.After(slowUpdateLimit):
		t.Fatal("the operation waited for a slow update")
	}
}

func TestReadsDoNotWaitForASlowUpdate(t *testing.T) {
	ctx := context.Background()
	reads := map[string]func(libraryrepo.Repository) error{
		"get note": func(repo libraryrepo.Repository) error {
			note, err := repo.GetNote(ctx, libraryrepo.GetNoteFilterOptions{ID: "kept"})
			if err == nil {
				assert.Equal(t, "Kept", note.Title)
			}
			return err
		},
		"list notes": func(repo libraryrepo.Repository) error {
			notes, err := repo.ListNotes(ctx, libraryrepo.ListNotesFilterOptions{Search: "kept"})
			assert.Len(t, notes, 1)
			return err
		},
		"get library": func(repo libraryrepo.Repository) error {
			lib, err := repo.GetLibrary(ctx)
			if err == nil {
				assert.False(t, lib.HasNotebook("slow"))
				assert.Equal(t, "Kept", lib.NoteByID("kept").Title)
			}
			return err
		},
		"counts": func(repo libraryrepo.Repository) error {
			_, err := repo.Counts(ctx)
			return err
		},
		"snapshot": func(repo libraryrepo.Repository) error {
			_, err := repo.SnapshotBytes(ctx)
			return err
		},
	}
	for name, read := range reads {
		t.Run(name, func(t *testing.T) {
			app, _ := openSharedProfile(t)
			finish := startSlowUpdate(t, app)
			finishesInTime(t, func() error { return read(app) })
			require.NoError(t, finish())
			note, err := app.GetNote(ctx, libraryrepo.GetNoteFilterOptions{ID: "kept"})
			require.NoError(t, err)
			assert.Equal(t, "Changed slowly", note.Title)
		})
	}
}

func TestCountsRepairDoesNotWaitForASlowUpdate(t *testing.T) {
	ctx := context.Background()
	app, _ := openSharedProfile(t)
	_, err := libraryrepo.Database(app).Exec(`DELETE FROM counts`)
	require.NoError(t, err)
	finish := startSlowUpdate(t, app)

	finishesInTime(t, func() error {
		counts, err := app.Counts(ctx)
		assert.Equal(t, 2, counts.Status["Active"])
		return err
	})
	require.NoError(t, finish())
}

func TestWritesDuringASlowUpdateAreAppliedAfterIt(t *testing.T) {
	ctx := context.Background()
	app, cli := openSharedProfile(t)
	finish := startSlowUpdate(t, app)
	written := make(chan error, 2)
	go func() {
		written <- app.UpdateNoteText(ctx, "kept", time.Now(), func(note *domain.Note) error {
			assert.Equal(t, "Changed slowly", note.Title)
			note.Body = "Edited meanwhile"
			return nil
		})
	}()
	go func() {
		written <- cli.UpdateLibrary(ctx, func(lib *domain.Library) (bool, error) {
			lib.Notebooks = append(lib.Notebooks, domain.Notebook{ID: "other", Name: "Other"})
			return true, nil
		})
	}()
	select {
	case err := <-written:
		t.Fatalf("a write finished inside the update: %v", err)
	case <-time.After(100 * time.Millisecond):
	}
	finishesInTime(t, func() error {
		_, err := app.GetLibrary(ctx)
		return err
	})
	require.NoError(t, finish())
	for range 2 {
		finishesInTime(t, func() error { return <-written })
	}

	lib, err := app.GetLibrary(ctx)
	require.NoError(t, err)
	assert.Equal(t, "Changed slowly", lib.NoteByID("kept").Title)
	assert.Equal(t, "Edited meanwhile", lib.NoteByID("kept").Body)
	assert.True(t, lib.HasNotebook("slow"))
	assert.True(t, lib.HasNotebook("other"))
}

func TestReadersNeverSeeHalfOfAnUpdate(t *testing.T) {
	ctx := context.Background()
	app, _ := openSharedProfile(t)
	done := make(chan error, 1)
	go func() {
		for turn := range 60 {
			err := app.UpdateLibrary(ctx, func(lib *domain.Library) (bool, error) {
				id := strconv.Itoa(turn)
				lib.Notebooks = append(lib.Notebooks, domain.Notebook{ID: id, Name: id})
				lib.Notes = append(lib.Notes, domain.Note{ID: id, NotebookID: &id, Title: id, Tags: []string{}, Status: domain.NoteStatusActive, UpdatedAt: 3})
				return true, nil
			})
			if err != nil {
				done <- err
				return
			}
		}
		done <- nil
	}()
	for {
		lib, err := app.GetLibrary(ctx)
		require.NoError(t, err)
		require.Equal(t, len(lib.Notebooks)-1, len(lib.Notes)-2)
		select {
		case err := <-done:
			require.NoError(t, err)
			return
		default:
		}
	}
}

func TestCloseWaitsForARunningUpdate(t *testing.T) {
	app, cli := openSharedProfile(t)
	finish := startSlowUpdate(t, app)
	closed := make(chan error, 1)
	go func() { closed <- app.Close() }()
	select {
	case err := <-closed:
		t.Fatalf("the library closed inside an update: %v", err)
	case <-time.After(100 * time.Millisecond):
	}
	require.NoError(t, finish())
	finishesInTime(t, func() error { return <-closed })
	assert.True(t, storedNoteIDs(t, cli)["kept"])
	lib, err := cli.GetLibrary(context.Background())
	require.NoError(t, err)
	assert.True(t, lib.HasNotebook("slow"))
}
