package engine_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCleanupLockSkipsBusyService(t *testing.T) {
	_, _, service, _ := canonicalBackupFixture(t)
	called, err := service.WithCleanupLock(func() error {
		inner, err := service.WithCleanupLock(func() error {
			t.Fatal("busy lock was acquired")
			return nil
		})
		require.NoError(t, err)
		require.False(t, inner)
		return nil
	})
	require.NoError(t, err)
	require.True(t, called)
}
