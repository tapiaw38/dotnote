package library_test

import (
	"context"
	"testing"

	libraryrepo "dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSyncWritesStopWhenInactiveOrLibraryDiffers(t *testing.T) {
	repository := openRepository(t)
	ctx := context.Background()
	lib, err := repository.GetLibrary(ctx)
	require.NoError(t, err)
	noteID := lib.Notes[0].ID
	require.NoError(t, repository.EnableSync(ctx, "user", "library"))
	listed := pendingByID(t, repository, domain.SyncKindNote, noteID)
	require.NoError(t, repository.DisableSync(ctx))
	err = repository.ApplyRemote(ctx, "library", nil, func(current *domain.Library, _ []domain.SyncBase) (*domain.Library, []domain.SyncBase, int64, []domain.SyncKey, error) {
		current.Notes[0].Title = "late"
		return current, nil, 3, nil, nil
	})
	require.ErrorIs(t, err, libraryrepo.ErrSyncInactive)
	after, err := repository.GetLibrary(ctx)
	require.NoError(t, err)
	assert.Equal(t, lib.Notes[0].Title, after.Notes[0].Title)
	require.ErrorIs(t, repository.ConfirmSync(ctx, "library", domain.SyncKindNote, noteID, listed.Stamp, 1, "base"), libraryrepo.ErrSyncInactive)
	require.ErrorIs(t, repository.SaveSyncInflight(ctx, "library", libraryrepo.SyncInflight{Kind: domain.SyncKindNote, ID: noteID, ObjectID: "obj"}), libraryrepo.ErrSyncInactive)
	require.NoError(t, repository.EnableSync(ctx, "user", "other"))
	require.ErrorIs(t, repository.ConfirmSync(ctx, "library", domain.SyncKindNote, noteID, listed.Stamp, 2, "base"), libraryrepo.ErrSyncInactive)
	bases, err := repository.ListSyncBases(ctx)
	require.NoError(t, err)
	assert.Empty(t, bases)
}

func TestSyncCountsAndLastSynced(t *testing.T) {
	repository := openRepository(t)
	ctx := context.Background()
	require.NoError(t, repository.EnableSync(ctx, "user", "library"))
	pending, err := repository.CountSyncPending(ctx)
	require.NoError(t, err)
	assert.Greater(t, pending, 0)
	require.NoError(t, repository.UpdateLibrary(ctx, func(lib *domain.Library) (bool, error) {
		lib.Notes = append(lib.Notes, domain.Note{ID: "copy", Title: "Draft (conflicted copy)", Body: "body", Tags: []string{}, Status: domain.NoteStatusActive, ConflictCopy: true})
		lib.Templates = append(lib.Templates, domain.Template{ID: "tmpl", Title: "Draft (conflicted copy)", Body: "body"})
		return true, nil
	}))
	conflicts, err := repository.CountSyncConflicts(ctx)
	require.NoError(t, err)
	assert.Equal(t, 2, conflicts)
	require.NoError(t, repository.SaveLastSyncedAt(ctx, "library", 42))
	at, err := repository.LastSyncedAt(ctx)
	require.NoError(t, err)
	require.NotNil(t, at)
	assert.Equal(t, int64(42), *at)
	require.NoError(t, repository.DisableSync(ctx))
	at, err = repository.LastSyncedAt(ctx)
	require.NoError(t, err)
	assert.Nil(t, at)
}
