package cloudaccount

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"dotnote/internal/adapters/integrations/authapi"
	"dotnote/internal/adapters/integrations/coreapi"
	"dotnote/internal/domain"

	"github.com/stretchr/testify/require"
)

type memorySecrets struct {
	mu     sync.Mutex
	values map[string]string
}

func (m *memorySecrets) Get(id string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	value, ok := m.values[id]
	if !ok {
		return "", ErrSignedOut
	}
	return value, nil
}
func (m *memorySecrets) Set(id, value string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.values[id] = value
	return nil
}
func (m *memorySecrets) Delete(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.values, id)
	return nil
}

func jwt(exp time.Time) string {
	payload, _ := json.Marshal(map[string]int64{"exp": exp.Unix()})
	return "aaa." + base64.RawURLEncoding.EncodeToString(payload) + ".sig"
}

func TestDeviceLoginRefreshAndAccount(t *testing.T) {
	refreshCalls := 0
	profileExists := false
	polls := 0
	auth := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/auth/device/start":
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{"device_code": "device-1", "user_code": "ABCD-EFGH", "expires_in": 600, "interval": 1})
		case "/auth/device/token":
			polls++
			if polls == 1 {
				w.WriteHeader(http.StatusAccepted)
				_, _ = w.Write([]byte(`{"status":"pending"}`))
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"token": jwt(time.Now().Add(20 * time.Second)), "refresh_token": "refresh-1", "data": map[string]string{"username": "ada", "email": "ada@example.com", "first_name": "Ada"}})
		case "/auth/refresh":
			refreshCalls++
			var body map[string]string
			_ = json.NewDecoder(r.Body).Decode(&body)
			require.Equal(t, "refresh-1", body["refresh_token"])
			_ = json.NewEncoder(w).Encode(map[string]any{"token": jwt(time.Now().Add(15 * time.Minute)), "refresh_token": "refresh-2", "data": map[string]string{"username": "ada", "email": "ada@example.com"}})
		case "/user/me":
			_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]string{"username": "ada", "email": "ada@example.com", "first_name": "Ada"}})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer auth.Close()
	var authURL string
	core := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/config":
			_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]string{"auth_url": authURL, "link_url": authURL + "/link"}})
		case r.Method == http.MethodGet && r.URL.Path == "/profile" && !profileExists:
			w.WriteHeader(http.StatusNotFound)
		case r.Method == http.MethodPost && r.URL.Path == "/profile":
			profileExists = true
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"data":{}}`))
		case r.URL.Path == "/profile/account":
			_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"entitlements": []string{"ai"}, "storage": map[string]int{"quota_bytes": 10, "used_bytes": 1}, "ai": map[string]int{"remaining_micro_usd": 9}}})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer core.Close()
	authURL = auth.URL
	secrets := &memorySecrets{values: map[string]string{}}
	cloud := New(authapi.NewClient(auth.Client()), coreapi.NewClient(core.Client()), secrets, domain.CloudEndpoints{CoreURL: core.URL})
	challenge, err := cloud.StartSignIn(context.Background())
	require.NoError(t, err)
	require.Equal(t, "ABCD-EFGH", challenge.UserCode)
	require.Contains(t, challenge.LinkURL, "code=ABCD-EFGH")
	_, pending, err := cloud.PollSignIn(context.Background())
	require.NoError(t, err)
	require.True(t, pending)
	identity, pending, err := cloud.PollSignIn(context.Background())
	require.NoError(t, err)
	require.False(t, pending)
	require.Equal(t, "ada", identity.ID)
	require.Equal(t, "refresh-1", secrets.values[refreshSecret])
	token, err := cloud.AccessToken(context.Background())
	require.NoError(t, err)
	require.NotEmpty(t, token)
	require.Equal(t, 1, refreshCalls)
	require.Equal(t, "refresh-2", secrets.values[refreshSecret])
	account, err := cloud.Account(context.Background())
	require.NoError(t, err)
	require.True(t, account.Has("ai"))
	require.Equal(t, "ada@example.com", account.Identity.Email)
	require.NoError(t, cloud.SignOut())
	_, signedIn := cloud.Current()
	require.False(t, signedIn)
	_, err = cloud.AccessToken(context.Background())
	require.ErrorIs(t, err, ErrSignedOut)
}

func TestDeviceSignInCancelAndExpiry(t *testing.T) {
	polls := 0
	auth := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/auth/device/start":
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{"device_code": "device-1", "user_code": "ABCD-EFGH", "expires_in": 600, "interval": 1})
		case "/auth/device/token":
			polls++
			if polls == 1 {
				w.WriteHeader(http.StatusGone)
				_, _ = w.Write([]byte(`{"code":"auth:device:expired","message":"expired"}`))
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"token": jwt(time.Now().Add(15 * time.Minute)), "refresh_token": "refresh-late", "data": map[string]string{"username": "ada", "email": "ada@example.com"}})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer auth.Close()
	core := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/config" {
			_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]string{"auth_url": auth.URL, "link_url": "http://127.0.0.1:9/link"}})
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer core.Close()
	secrets := &memorySecrets{values: map[string]string{}}
	cloud := New(authapi.NewClient(auth.Client()), coreapi.NewClient(core.Client()), secrets, domain.CloudEndpoints{CoreURL: core.URL})
	_, err := cloud.StartSignIn(context.Background())
	require.NoError(t, err)
	_, _, err = cloud.PollSignIn(context.Background())
	require.ErrorIs(t, err, authapi.ErrDeviceExpired)
	_, err = cloud.StartSignIn(context.Background())
	require.NoError(t, err)
	cloud.CancelSignIn()
	_, _, err = cloud.PollSignIn(context.Background())
	require.ErrorIs(t, err, ErrDeviceIdle)
	_, ok := secrets.values[refreshSecret]
	require.False(t, ok)
}

func TestRejectedRefreshSignsOut(t *testing.T) {
	auth := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"code":"auth:invalid-token"}`))
	}))
	defer auth.Close()
	secrets := &memorySecrets{values: map[string]string{refreshSecret: "stale"}}
	cloud := New(authapi.NewClient(auth.Client()), coreapi.NewClient(auth.Client()), secrets, domain.CloudEndpoints{AuthURL: auth.URL, CoreURL: auth.URL})
	_, err := cloud.AccessToken(context.Background())
	require.ErrorIs(t, err, ErrSessionEnded)
	_, ok := secrets.values[refreshSecret]
	require.False(t, ok)
}
