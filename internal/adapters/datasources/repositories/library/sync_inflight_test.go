package library_test

import (
	"context"
	"testing"

	libraryrepo "dotnote/internal/adapters/datasources/repositories/library"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSyncInflightRoundTripAndDisableClears(t *testing.T) {
	repository := openRepository(t)
	ctx := context.Background()
	require.NoError(t, repository.EnableSync(ctx, "user", "library"))
	item := libraryrepo.SyncInflight{Kind: "note", ID: "n", ObjectID: "obj", Revision: 2, ContentJSON: `{"format":1}`}
	require.NoError(t, repository.SaveSyncInflight(ctx, "library", item))
	listed, err := repository.ListSyncInflight(ctx)
	require.NoError(t, err)
	require.Equal(t, []libraryrepo.SyncInflight{item}, listed)
	bases, err := repository.ListSyncBases(ctx)
	require.NoError(t, err)
	assert.Empty(t, bases)
	require.NoError(t, repository.ClearSyncInflight(ctx, "note", "n"))
	listed, err = repository.ListSyncInflight(ctx)
	require.NoError(t, err)
	assert.Empty(t, listed)
	require.NoError(t, repository.SaveSyncInflight(ctx, "library", item))
	require.NoError(t, repository.DisableSync(ctx))
	listed, err = repository.ListSyncInflight(ctx)
	require.NoError(t, err)
	assert.Empty(t, listed)
}
