package bootstrap_test

import (
	"os"
	"path/filepath"
	"testing"

	"dotnote/internal/platform/bootstrap"
	"dotnote/internal/platform/config"
	"dotnote/internal/platform/libraryfile"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOpenCopiesAnExistingLibraryOnFirstUse(t *testing.T) {
	profile := config.Profile{Dir: t.TempDir()}
	require.NoError(t, bootstrap.New(profile).Close())

	session := bootstrap.Open(profile)
	require.NoError(t, session.LockError)
	require.NoError(t, session.RecoveryError)
	defer session.Lock.Close()
	defer func() { assert.NoError(t, session.Context.Close()) }()

	copies, err := filepath.Glob(filepath.Join(profile.Dir, "backups", "wails-first-run-*", libraryfile.Name))
	require.NoError(t, err)
	require.Len(t, copies, 1)
	info, err := os.Stat(copies[0])
	require.NoError(t, err)
	assert.Positive(t, info.Size())
}

func TestOpenNeverTouchesTheLibraryItCannotUse(t *testing.T) {
	tests := map[string]struct {
		prepare       func(*testing.T, config.Profile)
		lockError     bool
		recoveryError bool
	}{
		"another process owns the profile": {
			prepare: func(t *testing.T, profile config.Profile) {
				lock, err := profile.TryAcquireLock()
				require.NoError(t, err)
				t.Cleanup(func() { assert.NoError(t, lock.Close()) })
			},
			lockError: true,
		},
		"the first-use copy cannot be made": {
			prepare: func(t *testing.T, profile config.Profile) {
				require.NoError(t, os.WriteFile(filepath.Join(profile.Dir, "backups"), nil, 0o600))
			},
			recoveryError: true,
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			profile := config.Profile{Dir: t.TempDir()}
			tc.prepare(t, profile)

			session := bootstrap.Open(profile)
			if session.Lock != nil {
				defer session.Lock.Close()
			}

			assert.Equal(t, tc.lockError, session.LockError != nil)
			assert.Equal(t, tc.recoveryError, session.RecoveryError != nil)
			assert.NoFileExists(t, libraryfile.Path(profile.Dir))
			assert.NoError(t, session.Context.Close())
		})
	}
}
