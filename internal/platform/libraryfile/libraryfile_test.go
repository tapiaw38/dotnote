package libraryfile_test

import (
	"os"
	"path/filepath"
	"testing"

	"dotnote/internal/platform/libraryfile"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOwnsNothingWithoutAProfile(t *testing.T) {
	t.Chdir(t.TempDir())
	require.NoError(t, os.WriteFile(libraryfile.Name, nil, 0o600))

	assert.False(t, libraryfile.Owns("", libraryfile.Name))
}

func TestOwns(t *testing.T) {
	profile := t.TempDir()
	for _, name := range []string{"library.sqlite", "library.sqlite-wal", "library.sqlite-shm", "notes.json"} {
		require.NoError(t, os.WriteFile(filepath.Join(profile, name), []byte(name), 0o600))
	}
	alias := filepath.Join(t.TempDir(), "backup.sqlite")
	require.NoError(t, os.Link(libraryfile.Path(profile), alias))
	other := filepath.Join(t.TempDir(), "library.sqlite")
	require.NoError(t, os.WriteFile(other, []byte("library.sqlite"), 0o600))
	tests := map[string]struct {
		path  string
		owned bool
	}{
		"the database":                 {path: libraryfile.Path(profile), owned: true},
		"the write-ahead log":          {path: libraryfile.Path(profile) + "-wal", owned: true},
		"the shared memory":            {path: libraryfile.Path(profile) + "-shm", owned: true},
		"another name of the database": {path: alias, owned: true},
		"another library":              {path: other},
		"another profile file":         {path: filepath.Join(profile, "notes.json")},
		"a missing file":               {path: filepath.Join(profile, "missing.sqlite")},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.owned, libraryfile.Owns(profile, tc.path))
		})
	}
}
