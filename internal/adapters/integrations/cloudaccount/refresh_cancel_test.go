package cloudaccount

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"dotnote/internal/adapters/integrations/authapi"
	"dotnote/internal/adapters/integrations/coreapi"
	"dotnote/internal/domain"

	"github.com/stretchr/testify/require"
)

func TestCanceledRefreshKeepsRotatedToken(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	auth := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/auth/refresh" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		var body map[string]string
		_ = json.NewDecoder(r.Body).Decode(&body)
		require.Equal(t, "refresh-1", body["refresh_token"])
		close(started)
		<-release
		_ = json.NewEncoder(w).Encode(map[string]any{"token": jwt(time.Now().Add(15 * time.Minute)), "refresh_token": "refresh-2", "data": map[string]string{"username": "ada", "email": "ada@example.com"}})
	}))
	defer auth.Close()
	secrets := &memorySecrets{values: map[string]string{refreshSecret: "refresh-1"}}
	cloud := New(authapi.NewClient(auth.Client()), coreapi.NewClient(auth.Client()), secrets, domain.CloudEndpoints{AuthURL: auth.URL, CoreURL: auth.URL})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		_, err := cloud.AccessToken(ctx)
		done <- err
	}()
	<-started
	cancel()
	close(release)
	require.NoError(t, <-done)
	require.Equal(t, "refresh-2", secrets.values[refreshSecret])
	token, err := cloud.AccessToken(context.Background())
	require.NoError(t, err)
	require.NotEmpty(t, token)
}
