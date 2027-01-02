package cleanup_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"dotnote/internal/adapters/datasources/attachments"
	"dotnote/internal/domain"
	"dotnote/internal/usecases/cleanup"
	"dotnote/internal/usecases/library/librarytest"
	"github.com/stretchr/testify/require"
)

type backupLock struct{}

func (backupLock) WithCleanupLock(fn func() error) (bool, error) { return true, fn() }

type pending struct{ bodies []string }

func (p pending) WithPendingBodies(fn func([]string) error) error { return fn(p.bodies) }

func TestCleanupOrphansAndReferences(t *testing.T) {
	ctx := context.Background()
	profile := t.TempDir()
	repo := librarytest.OpenSQLite(t, profile, filepath.Join(profile, "notes.json"))
	files := attachments.New(profile)
	ids := make([]string, 4)
	for i := range ids {
		id, _, err := files.Add(fmt.Sprintf("%d.txt", i), []byte(fmt.Sprintf("file %d", i)))
		require.NoError(t, err)
		ids[i] = id
	}
	initial := time.Now().Add(time.Hour)
	now := initial
	old := initial.Add(-31 * 24 * time.Hour)
	for _, id := range ids {
		require.NoError(t, os.Chtimes(filepath.Join(profile, "attachments", id), old, old))
	}
	asset := func(id string) string { return "![x](dotnote-asset:" + id + ")" }
	require.NoError(t, repo.UpdateLibrary(ctx, func(lib *domain.Library) (bool, error) {
		lib.Notes[0].Revisions = append(lib.Notes[0].Revisions, domain.Revision{Body: asset(ids[1])})
		trash := lib.Notes[0].Clone()
		deleted := float64(initial.UnixMilli())
		trash.ID, trash.Body, trash.DeletedAt = "trashed-reference", asset(ids[3]), &deleted
		lib.Notes = append(lib.Notes, trash)
		return true, nil
	}))
	service := cleanup.New(repo, files, backupLock{}, pending{[]string{asset(ids[2])}}, func() time.Time { return now })
	require.NoError(t, service.CleanAttachments(ctx))
	now = initial.Add(29 * 24 * time.Hour)
	require.NoError(t, service.CleanAttachments(ctx))
	require.True(t, files.Has(ids[0]))
	now = initial.Add(31 * 24 * time.Hour)
	require.NoError(t, service.CleanAttachments(ctx))
	require.False(t, files.Has(ids[0]))
	require.True(t, files.Has(ids[1]))
	require.True(t, files.Has(ids[2]))
	require.True(t, files.Has(ids[3]))
}
