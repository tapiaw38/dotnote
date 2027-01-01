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

func TestPollSignInDropsTheTokenWhenTheCoreURLChanges(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	auth := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/auth/device/start":
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{"device_code": "device-1", "user_code": "ABCD-EFGH", "expires_in": 600, "interval": 1})
		case "/auth/device/token":
			close(started)
			<-release
			_ = json.NewEncoder(w).Encode(map[string]any{"token": jwt(time.Now().Add(15 * time.Minute)), "refresh_token": "refresh-1", "data": map[string]string{"username": "ada", "email": "ada@example.com"}})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer auth.Close()
	core := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/config" {
			_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]string{"auth_url": auth.URL, "link_url": auth.URL + "/link"}})
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer core.Close()
	secrets := &memorySecrets{values: map[string]string{}}
	cloud := New(authapi.NewClient(auth.Client()), coreapi.NewClient(core.Client()), secrets, domain.CloudEndpoints{CoreURL: core.URL})
	_, err := cloud.StartSignIn(context.Background())
	require.NoError(t, err)
	done := make(chan error, 1)
	go func() {
		_, _, pollErr := cloud.PollSignIn(context.Background())
		done <- pollErr
	}()
	<-started
	require.NoError(t, cloud.SetEndpoints(domain.CloudEndpoints{AuthURL: auth.URL, CoreURL: "https://core.example"}))
	close(release)
	require.Error(t, <-done)
	_, stored := secrets.values[refreshSecret]
	require.False(t, stored)
	_, signedIn := cloud.Current()
	require.False(t, signedIn)
}
