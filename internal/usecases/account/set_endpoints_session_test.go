package account

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"dotnote/internal/adapters/integrations"
	"dotnote/internal/adapters/integrations/authapi"
	"dotnote/internal/adapters/integrations/cloudaccount"
	"dotnote/internal/adapters/integrations/coreapi"
	"dotnote/internal/adapters/integrations/synccloud"
	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	"dotnote/internal/platform/errors/mappings"

	"github.com/stretchr/testify/require"
)

type sessionSecrets struct {
	mu     sync.Mutex
	values map[string]string
	fail   bool
}

func (s *sessionSecrets) Get(id string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	value, ok := s.values[id]
	if !ok {
		return "", cloudaccount.ErrSignedOut
	}
	return value, nil
}

func (s *sessionSecrets) Set(id, value string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.values[id] = value
	return nil
}

func (s *sessionSecrets) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.fail {
		return errors.New("keyring locked")
	}
	delete(s.values, id)
	return nil
}

func sessionJWT() string {
	return "aaa.eyJleHAiOjQxMDI0NDQ4MDB9.sig"
}

func signedInSession(t *testing.T, secrets *sessionSecrets) (cloudaccount.Session, *httptest.Server, *httptest.Server, *[]string) {
	t.Helper()
	auth := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"token": sessionJWT(), "refresh_token": "refresh-1", "data": map[string]string{"username": "ada", "email": "ada@example.com"}})
	}))
	t.Cleanup(auth.Close)
	seen := []string{}
	var mu sync.Mutex
	core := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		seen = append(seen, r.Header.Get("Authorization"))
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"data":{}}`))
	}))
	t.Cleanup(core.Close)
	secrets.values["refresh-token"] = "refresh-1"
	cloud := cloudaccount.New(authapi.NewClient(auth.Client()), coreapi.NewClient(core.Client()), secrets, domain.CloudEndpoints{AuthURL: auth.URL, CoreURL: core.URL})
	_, err := cloud.AccessToken(context.Background())
	require.NoError(t, err)
	return cloud, auth, core, &seen
}

func TestSetEndpointsSignsOutBeforeTheNewHost(t *testing.T) {
	secrets := &sessionSecrets{values: map[string]string{"library-key": "keep", "recovery-code": "keep"}}
	cloud, _, _, _ := signedInSession(t, secrets)
	next := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			t.Errorf("new host received %s", r.Header.Get("Authorization"))
		}
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer next.Close()
	app := appcontext.NewFactory(nil, &integrations.Integrations{CloudAccount: cloud}, appcontext.Config{})
	saved, err := NewSetEndpointsUsecase(app).Execute(context.Background(), SetEndpointsInput{CoreURL: next.URL})
	require.Nil(t, err)
	require.Equal(t, next.URL, saved.Data.CoreURL)
	_, signedIn := cloud.Current()
	require.False(t, signedIn)
	require.Equal(t, "keep", secrets.values["library-key"])
	require.Equal(t, "keep", secrets.values["recovery-code"])
	_, tokenErr := cloud.AccessToken(context.Background())
	require.Error(t, tokenErr)
	_, refreshStored := secrets.values["refresh-token"]
	require.False(t, refreshStored)
	client := synccloud.NewHTTPClient(cloud, next.Client())
	_, storeErr := client.GetLibrary(context.Background())
	require.Error(t, storeErr)
}

func TestSetEndpointsKeepsSessionWhenTheCoreURLIsUnchanged(t *testing.T) {
	secrets := &sessionSecrets{values: map[string]string{}}
	cloud, _, core, _ := signedInSession(t, secrets)
	app := appcontext.NewFactory(nil, &integrations.Integrations{CloudAccount: cloud}, appcontext.Config{})
	_, err := NewSetEndpointsUsecase(app).Execute(context.Background(), SetEndpointsInput{CoreURL: core.URL + "/"})
	require.Nil(t, err)
	_, signedIn := cloud.Current()
	require.True(t, signedIn)
	require.Equal(t, "refresh-1", secrets.values["refresh-token"])
}

func TestSetEndpointsKeepsTheURLWhenTheKeyringCannotDropTheToken(t *testing.T) {
	secrets := &sessionSecrets{values: map[string]string{}}
	cloud, _, core, _ := signedInSession(t, secrets)
	secrets.fail = true
	app := appcontext.NewFactory(nil, &integrations.Integrations{CloudAccount: cloud}, appcontext.Config{})
	_, err := NewSetEndpointsUsecase(app).Execute(context.Background(), SetEndpointsInput{CoreURL: "https://core.example"})
	require.NotNil(t, err)
	require.True(t, err.IsBasedOn(mappings.AccountKeyringLockedError))
	require.Equal(t, core.URL, cloud.Endpoints().CoreURL)
	require.Equal(t, "refresh-1", secrets.values["refresh-token"])
}

func TestSetEndpointsDropsATokenSavedByAnInFlightRefresh(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	auth := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		<-release
		_ = json.NewEncoder(w).Encode(map[string]any{"token": sessionJWT(), "refresh_token": "refresh-2", "data": map[string]string{"username": "ada"}})
	}))
	defer auth.Close()
	secrets := &sessionSecrets{values: map[string]string{"refresh-token": "refresh-1"}}
	cloud := cloudaccount.New(authapi.NewClient(auth.Client()), coreapi.NewClient(auth.Client()), secrets, domain.CloudEndpoints{AuthURL: auth.URL, CoreURL: auth.URL})
	app := appcontext.NewFactory(nil, &integrations.Integrations{CloudAccount: cloud}, appcontext.Config{})
	done := make(chan struct{})
	go func() {
		_, _ = cloud.AccessToken(context.Background())
		close(done)
	}()
	<-started
	changed := make(chan struct{})
	go func() {
		_, _ = NewSetEndpointsUsecase(app).Execute(context.Background(), SetEndpointsInput{CoreURL: "https://core.example"})
		close(changed)
	}()
	time.Sleep(20 * time.Millisecond)
	close(release)
	<-done
	<-changed
	_, stored := secrets.values["refresh-token"]
	require.False(t, stored)
	require.Equal(t, "https://core.example", cloud.Endpoints().CoreURL)
	_, signedIn := cloud.Current()
	require.False(t, signedIn)
}
