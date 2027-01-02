package cleanup_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"dotnote/internal/adapters/datasources/attachments"
	"dotnote/internal/usecases/cleanup"
	"dotnote/internal/usecases/library/librarytest"
	"github.com/stretchr/testify/require"
)

func TestReattachingOldOrphanRefreshesGracePeriod(t *testing.T) {
	ctx := context.Background()
	profile := t.TempDir()
	repo := librarytest.OpenSQLite(t, profile, filepath.Join(profile, "notes.json"))
	files := attachments.New(profile)
	data := []byte("reattached")
	id, _, err := files.Add("test.txt", data)
	require.NoError(t, err)
	now := time.Now()
	old := now.Add(-90 * 24 * time.Hour)
	require.NoError(t, os.Chtimes(filepath.Join(profile, "attachments", id), old, old))
	clock := now.Add(-31 * 24 * time.Hour)
	service := cleanup.New(repo, files, backupLock{}, nil, func() time.Time { return clock })
	require.NoError(t, service.CleanAttachments(ctx))
	_, _, err = files.Add("test.txt", data)
	require.NoError(t, err)
	clock = now
	require.NoError(t, service.CleanAttachments(ctx))
	require.True(t, files.Has(id))
}
