package attachments_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"dotnote/internal/adapters/datasources/attachments"
	"github.com/stretchr/testify/require"
)

func TestCleanupSerializesAttachmentWrites(t *testing.T) {
	store := attachments.New(t.TempDir())
	_, _, err := store.Add("first.txt", []byte("first"))
	require.NoError(t, err)
	started := make(chan struct{})
	done := make(chan error, 1)
	require.NoError(t, store.WithCleanup(func(files attachments.CleanupFiles) error {
		go func() {
			close(started)
			_, _, err := store.Add("second.txt", []byte("second"))
			done <- err
		}()
		<-started
		select {
		case err := <-done:
			t.Fatalf("write completed while cleanup held the lock: %v", err)
		case <-time.After(20 * time.Millisecond):
		}
		return nil
	}))
	require.NoError(t, <-done)
}

func TestCleanupIgnoresInvalidNamesAndSymlinks(t *testing.T) {
	profile := t.TempDir()
	store := attachments.New(profile)
	id, _, err := store.Add("a.txt", []byte("content"))
	require.NoError(t, err)
	root := filepath.Join(profile, "attachments")
	link := strings.Repeat("a", 64) + ".txt"
	require.NoError(t, os.WriteFile(filepath.Join(root, "invalid"), []byte("other"), 0600))
	if err := os.Symlink(filepath.Join(root, id), filepath.Join(root, link)); err != nil {
		t.Skip(err)
	}
	require.NoError(t, store.WithCleanup(func(files attachments.CleanupFiles) error {
		list, err := files.List()
		require.NoError(t, err)
		require.Len(t, list, 1)
		require.Equal(t, id, list[0].ID)
		require.Error(t, files.Remove(link))
		require.Error(t, files.Remove("invalid"))
		return files.Remove(id)
	}))
	_, err = os.Lstat(filepath.Join(root, link))
	require.NoError(t, err)
	_, err = os.Stat(filepath.Join(root, "invalid"))
	require.NoError(t, err)
}
