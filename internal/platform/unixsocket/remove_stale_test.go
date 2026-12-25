package unixsocket

import (
	"net"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRemoveStale(t *testing.T) {
	tests := map[string]struct {
		prepare func(t *testing.T, path string)
		err     error
	}{
		"when nothing is there": {prepare: func(*testing.T, string) {}},
		"when the socket was abandoned": {prepare: func(t *testing.T, path string) {
			listener, err := net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"})
			require.NoError(t, err)
			listener.SetUnlinkOnClose(false)
			require.NoError(t, listener.Close())
		}},
		"when a process is listening": {prepare: func(t *testing.T, path string) {
			listener, err := net.Listen("unix", path)
			require.NoError(t, err)
			t.Cleanup(func() { listener.Close() })
		}, err: ErrListening},
		"when a regular file holds the path": {prepare: func(t *testing.T, path string) {
			require.NoError(t, os.WriteFile(path, nil, 0o600))
		}, err: ErrOccupied},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "s")
			tc.prepare(t, path)
			assert.ErrorIs(t, RemoveStale(path), tc.err)
		})
	}
}
