package capturesocket

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"dotnote/internal/platform/unixsocket"
	"dotnote/internal/usecases/capture"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestQuickCaptureReachesAProfileWithALongPath(t *testing.T) {
	profile := filepath.Join(t.TempDir(), strings.Repeat("long-profile-", 12))
	notebook := "book"
	host := NewHost(profile, capture.Usecases{}, func() *string { return &notebook }, nil)
	t.Cleanup(func() {
		host.Stop()
		_ = os.RemoveAll(filepath.Dir(host.Path()))
	})
	require.Less(t, len(host.Path()), unixsocket.MaxPathLength)
	require.NoError(t, host.Start())

	got, err := NewClient(profile).Context(context.Background())

	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, notebook, *got)
}

func TestQuickCaptureKeepsItsPlaceInAShortProfile(t *testing.T) {
	profile := filepath.Join(os.TempDir(), "dn-short")

	assert.Equal(t, filepath.Join(profile, "capture.sock"), socketPath(profile))
}
