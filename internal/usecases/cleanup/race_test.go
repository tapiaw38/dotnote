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

type pausedFiles struct {
	attachments.Repository
	entered chan struct{}
	release chan struct{}
}

func (p *pausedFiles) WithCleanup(fn func(attachments.CleanupFiles) error) error {
	return p.Repository.WithCleanup(func(files attachments.CleanupFiles) error {
		close(p.entered)
		<-p.release
		return fn(files)
	})
}

func TestConcurrentAttachSurvivesCleanup(t *testing.T) {
	ctx := context.Background()
	profile := t.TempDir()
	repo := librarytest.OpenSQLite(t, profile, filepath.Join(profile, "notes.json"))
	files := attachments.New(profile)
	data := []byte("concurrent attach")
	id, _, err := files.Add("test.txt", data)
	require.NoError(t, err)
	now := time.Now().Add(time.Hour)
	require.NoError(t, os.Chtimes(filepath.Join(profile, "attachments", id), now.Add(-90*24*time.Hour), now.Add(-90*24*time.Hour)))
	service := cleanup.New(repo, files, backupLock{}, nil, func() time.Time { return now })
	require.NoError(t, service.CleanAttachments(ctx))
	now = now.Add(31 * 24 * time.Hour)
	paused := &pausedFiles{Repository: files, entered: make(chan struct{}), release: make(chan struct{})}
	service = cleanup.New(repo, paused, backupLock{}, nil, func() time.Time { return now })
	cleaned := make(chan error, 1)
	go func() { cleaned <- service.CleanAttachments(ctx) }()
	<-paused.entered
	started, added := make(chan struct{}), make(chan error, 1)
	go func() {
		close(started)
		_, _, err := files.Add("test.txt", data)
		added <- err
	}()
	<-started
	close(paused.release)
	require.NoError(t, <-cleaned)
	require.NoError(t, <-added)
	require.True(t, files.Has(id))
}

func TestReferenceAddedBeforeSecondReadSurvives(t *testing.T) {
	ctx := context.Background()
	profile := t.TempDir()
	repo := librarytest.OpenSQLite(t, profile, filepath.Join(profile, "notes.json"))
	files := attachments.New(profile)
	id, _, err := files.Add("test.txt", []byte("test"))
	require.NoError(t, err)
	now := time.Now().Add(time.Hour)
	require.NoError(t, os.Chtimes(filepath.Join(profile, "attachments", id), now.Add(-90*24*time.Hour), now.Add(-90*24*time.Hour)))
	service := cleanup.New(repo, files, backupLock{}, nil, func() time.Time { return now })
	require.NoError(t, service.CleanAttachments(ctx))
	now = now.Add(31 * 24 * time.Hour)
	paused := &pausedFiles{Repository: files, entered: make(chan struct{}), release: make(chan struct{})}
	service = cleanup.New(repo, paused, backupLock{}, nil, func() time.Time { return now })
	done := make(chan error, 1)
	go func() { done <- service.CleanAttachments(ctx) }()
	<-paused.entered
	require.NoError(t, repo.UpdateLibrary(ctx, func(lib *domain.Library) (bool, error) {
		lib.Notes[0].Body = fmt.Sprintf("![x](dotnote-asset:%s)", id)
		return true, nil
	}))
	close(paused.release)
	require.NoError(t, <-done)
	require.True(t, files.Has(id))
}
