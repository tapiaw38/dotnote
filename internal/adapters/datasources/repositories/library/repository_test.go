package library_test

import (
	"context"
	"fmt"
	"path/filepath"
	"sync"
	"testing"

	libraryrepo "dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/adapters/datasources/templates"
	"dotnote/internal/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func openRepository(t *testing.T) libraryrepo.Repository {
	t.Helper()
	profile := t.TempDir()
	repository, err := libraryrepo.OpenRepository(context.Background(), profile, filepath.Join(profile, "notes.json"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = repository.Close() })
	require.NoError(t, repository.Initialize(context.Background(), templates.StarterLibrary()))
	return repository
}

func TestRepository_CanceledContext(t *testing.T) {
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	tests := map[string]func(libraryrepo.Repository) error{
		"when loading the library": func(r libraryrepo.Repository) error { _, err := r.GetLibrary(canceled); return err },
		"when saving the library": func(r libraryrepo.Repository) error {
			return r.SaveLibrary(canceled, templates.StarterLibrary())
		},
		"when reading a note": func(r libraryrepo.Repository) error {
			_, err := r.GetNote(canceled, libraryrepo.GetNoteFilterOptions{ID: "n"})
			return err
		},
		"when listing notes": func(r libraryrepo.Repository) error {
			_, err := r.ListNotes(canceled, libraryrepo.ListNotesFilterOptions{})
			return err
		},
		"when counting": func(r libraryrepo.Repository) error { _, err := r.Counts(canceled); return err },
		"when taking a snapshot": func(r libraryrepo.Repository) error {
			_, err := r.SnapshotBytes(canceled)
			return err
		},
	}
	repository := openRepository(t)
	for name, call := range tests {
		t.Run(name, func(t *testing.T) {
			assert.ErrorIs(t, call(repository), context.Canceled)
		})
	}
}

func TestRepository_GetNoteNotFound(t *testing.T) {
	note, err := openRepository(t).GetNote(context.Background(), libraryrepo.GetNoteFilterOptions{ID: "missing"})
	assert.NoError(t, err)
	assert.Nil(t, note)
}

func TestRepository_UpdateLibraryRejectsInvalidData(t *testing.T) {
	err := openRepository(t).UpdateLibrary(context.Background(), func(lib *domain.Library) (bool, error) {
		lib.Notes = append(lib.Notes, domain.Note{ID: "bad", Title: "Bad", Tags: []string{}, Status: "Later", UpdatedAt: 1})
		return true, nil
	})
	var invalid *libraryrepo.InvalidDataError
	assert.ErrorAs(t, err, &invalid)
}

func TestRepository_ConcurrentUpdatesAreNotLost(t *testing.T) {
	repository := openRepository(t)
	var wait sync.WaitGroup
	for index := range 8 {
		wait.Add(1)
		go func() {
			defer wait.Done()
			err := repository.UpdateLibrary(context.Background(), func(lib *domain.Library) (bool, error) {
				lib.Notes = append(lib.Notes, domain.Note{ID: fmt.Sprintf("note-%d", index), Title: "N", Tags: []string{}, Status: domain.NoteStatusActive, UpdatedAt: 1})
				return true, nil
			})
			assert.NoError(t, err)
		}()
	}
	wait.Wait()
	lib, err := repository.GetLibrary(context.Background())
	require.NoError(t, err)
	assert.Len(t, lib.Notes, len(templates.StarterLibrary().Notes)+8)
}
