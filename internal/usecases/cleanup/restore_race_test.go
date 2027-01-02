package cleanup_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"dotnote/internal/adapters/datasources/attachments"
	"dotnote/internal/adapters/datasources/backupfiles"
	"dotnote/internal/adapters/datasources/repositories/library"
	backups "dotnote/internal/usecases/backups/engine"
	"dotnote/internal/usecases/cleanup"
	"dotnote/internal/usecases/library/librarytest"
	"github.com/stretchr/testify/require"
)

type pausedRestore struct {
	library.Repository
	entered chan struct{}
	release chan struct{}
}

func (r pausedRestore) RestoreSnapshotBytes(ctx context.Context, data []byte) error {
	close(r.entered)
	<-r.release
	return r.Repository.RestoreSnapshotBytes(ctx, data)
}

func TestCleanupSkipsRunningRestore(t *testing.T) {
	ctx := context.Background()
	profile := t.TempDir()
	repo := librarytest.OpenSQLite(t, profile, filepath.Join(profile, "notes.json"))
	files := attachments.New(profile)
	paused := pausedRestore{repo, make(chan struct{}), make(chan struct{})}
	backup := backups.New(paused, backupfiles.New(), files)
	path := filepath.Join(t.TempDir(), "backup.sqlite")
	require.NoError(t, backup.Create(ctx, path, false))
	id, _, err := files.Add("test.txt", []byte("restore race"))
	require.NoError(t, err)
	now := time.Now()
	old := now.Add(-90 * 24 * time.Hour)
	require.NoError(t, os.Chtimes(filepath.Join(profile, "attachments", id), old, old))
	clock := now.Add(-31 * 24 * time.Hour)
	service := cleanup.New(repo, files, backup, nil, func() time.Time { return clock })
	require.NoError(t, service.CleanAttachments(ctx))
	clock = now
	done := make(chan error, 1)
	go func() { _, err := backup.Restore(ctx, path, profile); done <- err }()
	<-paused.entered
	require.NoError(t, service.CleanAttachments(ctx))
	require.True(t, files.Has(id))
	close(paused.release)
	require.NoError(t, <-done)
	require.True(t, files.Has(id))
}
