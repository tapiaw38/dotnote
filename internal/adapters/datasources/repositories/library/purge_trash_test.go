package library_test

import (
	"context"
	"testing"
	"time"

	"dotnote/internal/domain"
	"github.com/stretchr/testify/require"
)

func TestPurgeTrashRetainsRecentNote(t *testing.T) {
	ctx := context.Background()
	repo := openRepository(t)
	now := time.Now().Truncate(time.Millisecond)
	require.NoError(t, repo.PurgeTrash(ctx, now.Add(-31*24*time.Hour)))
	old := float64(now.Add(-31 * 24 * time.Hour).UnixMilli())
	recent := float64(now.Add(-29 * 24 * time.Hour).UnixMilli())
	require.NoError(t, repo.UpdateLibrary(ctx, func(lib *domain.Library) (bool, error) {
		first, second := lib.Notes[0].Clone(), lib.Notes[0].Clone()
		first.ID, first.DeletedAt = "old-trash", &old
		second.ID, second.DeletedAt = "recent-trash", &recent
		lib.Notes = append(lib.Notes, first, second)
		return true, nil
	}))
	require.NoError(t, repo.PurgeTrash(ctx, now))
	lib, err := repo.GetLibrary(ctx)
	require.NoError(t, err)
	require.Nil(t, lib.NoteByID("old-trash"))
	require.NotNil(t, lib.NoteByID("recent-trash"))
}

func TestPurgeTrashGracePeriodAndRestore(t *testing.T) {
	ctx := context.Background()
	repo := openRepository(t)
	now := time.Now().Truncate(time.Millisecond)
	old := float64(now.Add(-90 * 24 * time.Hour).UnixMilli())
	recent := float64(now.Add(-29 * 24 * time.Hour).UnixMilli())
	require.NoError(t, repo.UpdateLibrary(ctx, func(lib *domain.Library) (bool, error) {
		first, second := lib.Notes[0].Clone(), lib.Notes[0].Clone()
		first.ID, first.DeletedAt = "old-trash", &old
		second.ID, second.DeletedAt = "recent-trash", &recent
		lib.Notes = append(lib.Notes, first, second)
		return true, nil
	}))
	require.NoError(t, repo.PurgeTrash(ctx, now))
	lib, err := repo.GetLibrary(ctx)
	require.NoError(t, err)
	require.NotNil(t, lib.NoteByID("old-trash"))
	require.NoError(t, repo.PurgeTrash(ctx, now.Add(29*24*time.Hour)))
	lib, err = repo.GetLibrary(ctx)
	require.NoError(t, err)
	require.NotNil(t, lib.NoteByID("old-trash"))
	snapshot, err := repo.SnapshotBytes(ctx)
	require.NoError(t, err)
	require.NoError(t, repo.PurgeTrash(ctx, now.Add(31*24*time.Hour)))
	lib, err = repo.GetLibrary(ctx)
	require.NoError(t, err)
	require.Nil(t, lib.NoteByID("old-trash"))
	require.NoError(t, repo.RestoreSnapshotBytes(ctx, snapshot))
	require.NoError(t, repo.PurgeTrash(ctx, time.Now().Add(29*24*time.Hour)))
	lib, err = repo.GetLibrary(ctx)
	require.NoError(t, err)
	require.NotNil(t, lib.NoteByID("old-trash"))
	require.NoError(t, repo.PurgeTrash(ctx, time.Now().Add(31*24*time.Hour)))
	lib, err = repo.GetLibrary(ctx)
	require.NoError(t, err)
	require.Nil(t, lib.NoteByID("old-trash"))
}
