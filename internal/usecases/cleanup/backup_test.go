package cleanup_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"dotnote/internal/adapters/datasources/attachments"
	backups "dotnote/internal/usecases/backups/engine"
	"dotnote/internal/usecases/cleanup"
	"dotnote/internal/usecases/library/librarytest"
	"github.com/stretchr/testify/require"
)

func TestCleanupSkipsWhileBackupLockIsHeld(t *testing.T) {
	ctx := context.Background()
	profile := t.TempDir()
	repo := librarytest.OpenSQLite(t, profile, filepath.Join(profile, "notes.json"))
	files := attachments.New(profile)
	id, _, err := files.Add("test.txt", []byte("backup race"))
	require.NoError(t, err)
	now := time.Now()
	old := now.Add(-90 * 24 * time.Hour)
	require.NoError(t, os.Chtimes(filepath.Join(profile, "attachments", id), old, old))
	backup := backups.New(repo, nil, files)
	clock := now.Add(-31 * 24 * time.Hour)
	service := cleanup.New(repo, files, backup, nil, func() time.Time { return clock })
	require.NoError(t, service.CleanAttachments(ctx))
	clock = now
	locked := make(chan struct{})
	release := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		_, _ = backup.WithCleanupLock(func() error { close(locked); <-release; return nil })
	}()
	<-locked
	require.NoError(t, service.CleanAttachments(ctx))
	require.True(t, files.Has(id))
	close(release)
	<-done
	require.NoError(t, service.CleanAttachments(ctx))
	require.False(t, files.Has(id))
}
