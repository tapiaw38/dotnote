package bootstrap_test

import (
	"os"
	"path/filepath"
	"testing"

	"dotnote/internal/adapters/datasources/agentproposals"
	"dotnote/internal/platform/bootstrap"
	"dotnote/internal/platform/config"

	"github.com/stretchr/testify/require"
)

func TestBlockedProfileDoesNotTouchProposalFile(t *testing.T) {
	profile := config.Profile{Dir: t.TempDir()}
	store := agentproposals.New(profile.Dir)
	before := []byte("invalid content preserved while locked")
	require.NoError(t, store.Save(before))
	lock, err := profile.TryAcquireLock()
	require.NoError(t, err)
	defer lock.Close()

	session := bootstrap.Open(profile)
	require.Error(t, session.LockError)
	require.NoError(t, session.Context.Close())
	actual, err := os.ReadFile(filepath.Join(profile.Dir, "agent-proposals.json"))
	require.NoError(t, err)
	require.Equal(t, before, actual)
}
