package authapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDeviceRefreshAndMe(t *testing.T) {
	polls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/auth/device/start":
			var body map[string]string
			require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
			require.Equal(t, "desk", body["device_name"])
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{"device_code": "device-1", "user_code": "ABCD-EFGH", "expires_in": 600, "interval": 5})
		case "/auth/device/token":
			polls++
			if polls == 1 {
				w.WriteHeader(http.StatusAccepted)
				_, _ = w.Write([]byte(`{"status":"pending"}`))
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"token": "access-1", "refresh_token": "refresh-1", "data": map[string]string{"username": "ada", "email": "ada@example.com", "first_name": "Ada", "last_name": "Lovelace"}})
		case "/auth/refresh":
			_ = json.NewEncoder(w).Encode(map[string]any{"token": "access-2", "refresh_token": "refresh-2", "data": map[string]string{"username": "ada", "email": "ada@example.com"}})
		case "/user/me":
			require.Equal(t, "Bearer access-1", r.Header.Get("Authorization"))
			_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]string{"username": "ada", "email": "ada@example.com", "first_name": "Ada"}})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()
	client := NewClient(server.Client())
	started, err := client.StartDevice(context.Background(), server.URL, "desk")
	require.NoError(t, err)
	require.Equal(t, "ABCD-EFGH", started.UserCode)
	pending, _, _, err := client.PollDevice(context.Background(), server.URL, started.DeviceCode)
	require.NoError(t, err)
	require.True(t, pending)
	pending, tokens, identity, err := client.PollDevice(context.Background(), server.URL, started.DeviceCode)
	require.NoError(t, err)
	require.False(t, pending)
	require.Equal(t, "access-1", tokens.Access)
	require.Equal(t, "Ada Lovelace", identity.Name)
	refreshed, _, err := client.Refresh(context.Background(), server.URL, "refresh-1")
	require.NoError(t, err)
	require.Equal(t, "refresh-2", refreshed.Refresh)
	me, err := client.Me(context.Background(), server.URL, "access-1")
	require.NoError(t, err)
	require.Equal(t, "ada", me.ID)
}

func TestDeviceTokenExpiry(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusGone)
		_, _ = w.Write([]byte(`{"code":"auth:device:expired","message":"expired"}`))
	}))
	defer server.Close()
	_, _, _, err := NewClient(server.Client()).PollDevice(context.Background(), server.URL, "device-1")
	require.ErrorIs(t, err, ErrDeviceExpired)
}
