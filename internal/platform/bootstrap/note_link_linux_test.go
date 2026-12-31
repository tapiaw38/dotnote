package bootstrap

import (
	"errors"
	"net"
	"path/filepath"
	"testing"
	"time"

	"dotnote/internal/platform/config"
	"github.com/stretchr/testify/require"
)

func TestExistingAppCaptureSocketAvoidsLockDelay(t *testing.T) {
	profile := config.Profile{Dir: t.TempDir()}
	lock, err := profile.TryAcquireLock()
	require.NoError(t, err)
	defer lock.Close()
	listener, err := net.Listen("unix", filepath.Join(profile.Dir, "capture.sock"))
	if errors.Is(err, net.ErrClosed) {
		t.Skip("Unix sockets unavailable")
	}
	require.NoError(t, err)
	defer listener.Close()
	started := time.Now()
	session := Open(profile)
	require.ErrorIs(t, session.LockError, config.ErrProfileInUse)
	require.Less(t, time.Since(started), 300*time.Millisecond)
	require.NoError(t, session.Context.Close())
}
