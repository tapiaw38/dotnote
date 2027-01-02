package attachments_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"dotnote/internal/adapters/datasources/attachments"
	"github.com/stretchr/testify/require"
)

func TestExistingAttachmentGetsFreshModificationTime(t *testing.T) {
	profile := t.TempDir()
	store := attachments.New(profile)
	data := []byte("test attachment")
	id, _, err := store.Add("test.txt", data)
	require.NoError(t, err)
	path := filepath.Join(profile, "attachments", id)
	old := time.Now().Add(-60 * 24 * time.Hour)
	for _, operation := range []func() error{
		func() error { _, _, err := store.Add("test.txt", data); return err },
		func() error { return store.Put(id, data) },
	} {
		require.NoError(t, os.Chtimes(path, old, old))
		require.NoError(t, operation())
		info, err := os.Stat(path)
		require.NoError(t, err)
		require.True(t, info.ModTime().After(old.Add(24*time.Hour)))
	}
}
