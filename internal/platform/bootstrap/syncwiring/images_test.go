package syncwiring_test

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/adapters/datasources/templates"
	"dotnote/internal/platform/bootstrap/syncwiring"
	"github.com/stretchr/testify/require"
)

func TestObserverForwardsImageState(t *testing.T) {
	ctx := context.Background()
	profile := t.TempDir()
	repo, err := library.OpenRepository(ctx, profile, filepath.Join(profile, "notes.json"))
	require.NoError(t, err)
	defer repo.Close()
	require.NoError(t, repo.Initialize(ctx, templates.StarterLibrary()))
	observer := syncwiring.New(repo)
	require.NoError(t, observer.SaveSyncCompressImages(ctx, false))
	enabled, err := observer.SyncCompressImages(ctx)
	require.NoError(t, err)
	require.False(t, enabled)
	source, stored := strings.Repeat("a", 64)+".png", strings.Repeat("b", 64)+".jpg"
	require.NoError(t, repo.SaveAttachmentAlias(ctx, source, stored))
	aliases, err := observer.ListAttachmentAliases(ctx)
	require.NoError(t, err)
	require.Equal(t, stored, aliases[source])
}
