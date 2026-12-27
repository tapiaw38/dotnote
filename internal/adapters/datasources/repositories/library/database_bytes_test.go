package library_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	libraryrepo "dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDatabaseBytesIncludesTheLatestWritesAndKeepsTheLibraryOpen(t *testing.T) {
	ctx := context.Background()
	profile := t.TempDir()
	repository, err := libraryrepo.OpenRepository(ctx, profile, filepath.Join(profile, "notes.json"))
	require.NoError(t, err)
	defer func() { assert.NoError(t, repository.Close()) }()
	require.NoError(t, repository.Initialize(ctx, &domain.Library{Notes: []domain.Note{{ID: "first", Title: "First", Status: domain.NoteStatusActive, Tags: []string{}}}}))

	data, err := repository.DatabaseBytes(ctx)
	require.NoError(t, err)

	copied := filepath.Join(t.TempDir(), "copy.sqlite")
	require.NoError(t, os.WriteFile(copied, data, 0o600))
	snapshot, err := repository.SnapshotLibrary(ctx, data)
	require.NoError(t, err)
	require.Len(t, snapshot.Notes, 1)
	assert.False(t, repository.OwnsFile(copied))
	require.NoError(t, repository.UpdateLibrary(ctx, func(library *domain.Library) (bool, error) {
		library.Notes = append(library.Notes, domain.Note{ID: "second", Title: "Second", Status: domain.NoteStatusActive, Tags: []string{}})
		return true, nil
	}))
	current, err := repository.GetLibrary(ctx)
	require.NoError(t, err)
	assert.Len(t, current.Notes, 2)
}
