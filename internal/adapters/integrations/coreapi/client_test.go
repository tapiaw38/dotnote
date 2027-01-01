package coreapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"dotnote/internal/domain"

	"github.com/stretchr/testify/require"
)

func TestProfileAccountAndPresign(t *testing.T) {
	created := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "Bearer access", r.Header.Get("Authorization"))
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/profile" && !created:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"code":"profile:not-found"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/profile":
			created = true
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"data":{"id":"ada"}}`))
		case r.URL.Path == "/profile/account":
			_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{
				"plan": map[string]string{"code": "combo", "name": "Combo"}, "entitlements": []string{"sync", "ai"},
				"storage": map[string]int{"quota_bytes": 100, "used_bytes": 40},
				"ai":      map[string]any{"remaining_micro_usd": 1500000, "used_percent": 25, "near_limit": false},
			}})
		case r.URL.Path == "/sync/presign":
			var input PresignRequest
			require.NoError(t, json.NewDecoder(r.Body).Decode(&input))
			require.Equal(t, "write", input.Operation)
			require.Equal(t, "v1/format.json", input.ObjectKey)
			require.Equal(t, int64(2), input.SizeBytes)
			_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"url": "http://127.0.0.1/object", "method": "PUT", "object_key": "ada/v1/format.json", "headers": map[string]string{"Content-Length": "2"}}})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()
	client := NewClient(server.Client())
	require.ErrorIs(t, client.GetProfile(context.Background(), server.URL, "access"), ErrNotFound)
	require.NoError(t, client.CreateProfile(context.Background(), server.URL, "access", domain.AccountIdentity{Email: "ada@example.com", Name: "Ada"}))
	account, err := client.GetAccount(context.Background(), server.URL, "access")
	require.NoError(t, err)
	require.Equal(t, "Combo", account.Plan.Name)
	require.Equal(t, int64(60), account.Storage.AvailableBytes())
	signed, err := client.Presign(context.Background(), server.URL, "access", PresignRequest{Operation: "write", ObjectKey: "v1/format.json", SizeBytes: 2})
	require.NoError(t, err)
	require.Equal(t, "PUT", signed.Method)
	require.Equal(t, "ada/v1/format.json", signed.ObjectKey)
}

func TestConfigIsPublic(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/config", r.URL.Path)
		require.Empty(t, r.Header.Get("Authorization"))
		_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]string{"auth_url": "http://127.0.0.1:18081", "link_url": "http://127.0.0.1:18082/link"}})
	}))
	defer server.Close()
	endpoints, link, err := NewClient(server.Client()).Config(context.Background(), server.URL)
	require.NoError(t, err)
	require.Equal(t, "http://127.0.0.1:18081", endpoints.AuthURL)
	require.Equal(t, "http://127.0.0.1:18082/link", link)
}

func TestPresignQuota(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"code":"sync:quota","message":"full"}`))
	}))
	defer server.Close()
	_, err := NewClient(server.Client()).Presign(context.Background(), server.URL, "access", PresignRequest{Operation: "write", ObjectKey: "v1/blobs/a", SizeBytes: 9})
	require.ErrorIs(t, err, ErrQuota)
}
