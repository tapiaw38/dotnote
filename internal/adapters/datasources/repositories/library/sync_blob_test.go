package library_test

import (
	"context"
	"testing"

	libraryrepo "dotnote/internal/adapters/datasources/repositories/library"
	"github.com/stretchr/testify/require"
)

func TestSyncBlobUpsertIgnoresOlderRevisionAndClearsOnDisable(t *testing.T) {
	repository := openRepository(t)
	ctx := context.Background()
	require.NoError(t, repository.EnableSync(ctx, "user", "library"))
	require.NoError(t, repository.SaveSyncBlob(ctx, "library", libraryrepo.SyncBlob{EntityID: "aa", Revision: 2, ObjectID: "obj"}))
	require.NoError(t, repository.SaveSyncBlob(ctx, "library", libraryrepo.SyncBlob{EntityID: "aa", Revision: 1, ObjectID: "old"}))
	rows, err := repository.ListSyncBlobs(ctx)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	require.Equal(t, int64(2), rows[0].Revision)
	require.Equal(t, "obj", rows[0].ObjectID)
	require.ErrorIs(t, repository.SaveSyncBlob(ctx, "other", libraryrepo.SyncBlob{EntityID: "bb", Revision: 1}), libraryrepo.ErrSyncInactive)
	require.NoError(t, repository.DisableSync(ctx))
	rows, err = repository.ListSyncBlobs(ctx)
	require.NoError(t, err)
	require.Empty(t, rows)
}
