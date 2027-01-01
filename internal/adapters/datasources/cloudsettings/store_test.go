package cloudsettings

import (
	"os"
	"testing"

	"dotnote/internal/domain"

	"github.com/stretchr/testify/require"
)

func TestStoreRoundTrip(t *testing.T) {
	store := New(t.TempDir())
	loaded, err := store.Load()
	require.NoError(t, err)
	require.Empty(t, loaded.AuthURL)
	require.Equal(t, domain.DefaultCoreURL, loaded.CoreURL)
	require.NoError(t, store.Save(domain.CloudEndpoints{CoreURL: "http://127.0.0.1:18080"}))
	loaded, err = store.Load()
	require.NoError(t, err)
	require.Equal(t, "http://127.0.0.1:18080", loaded.CoreURL)
	require.NoError(t, store.Save(domain.CloudEndpoints{AuthURL: " https://auth.example/ ", CoreURL: "https://core.example/"}))
	loaded, err = store.Load()
	require.NoError(t, err)
	require.Equal(t, "https://auth.example", loaded.AuthURL)
	require.Equal(t, "https://core.example", loaded.CoreURL)
	require.NoError(t, store.Save(domain.CloudEndpoints{AuthURL: "https://auth.example", CoreURL: "http://app.dotnote.localhost/link"}))
	loaded, err = store.Load()
	require.NoError(t, err)
	require.Empty(t, loaded.AuthURL)
	require.Equal(t, domain.DefaultCoreURL, loaded.CoreURL)
	saved, err := os.ReadFile(store.path)
	require.NoError(t, err)
	require.Contains(t, string(saved), "http://app.dotnote.localhost/link")
}
