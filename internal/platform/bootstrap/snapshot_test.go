package bootstrap_test

import (
	"os"
	"path/filepath"
	"testing"

	"dotnote/internal/platform/bootstrap"
	"dotnote/internal/platform/config"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFirstUseSnapshotWithTheLibraryOpen(t *testing.T) {
	profile := config.Profile{Dir: t.TempDir()}
	lock, err := profile.TryAcquireLock()
	require.NoError(t, err)
	defer lock.Close()
	app := bootstrap.New(profile)
	defer func() { assert.NoError(t, app.Close()) }()

	snapshot, err := profile.SnapshotFirstUse()

	require.NoError(t, err)
	info, err := os.Stat(filepath.Join(snapshot, "library.sqlite"))
	require.NoError(t, err)
	assert.Positive(t, info.Size())
}
