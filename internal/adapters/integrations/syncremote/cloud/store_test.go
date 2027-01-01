package cloud

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"dotnote/internal/adapters/integrations/cloudaccount"
	"dotnote/internal/adapters/integrations/coreapi"
	"dotnote/internal/domain"

	"github.com/stretchr/testify/require"
)

type stubSession struct {
	token string
	core  string
	err   error
}

func (s stubSession) AccessToken(context.Context) (string, error) { return s.token, s.err }
func (s stubSession) Endpoints() domain.CloudEndpoints {
	return domain.CloudEndpoints{AuthURL: s.core, CoreURL: s.core}
}

func TestCloudStoreRoundTripAgainstPresign(t *testing.T) {
	objects := map[string][]byte{}
	var mu sync.Mutex
	storage := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		switch r.Method {
		case http.MethodPut:
			body, _ := io.ReadAll(r.Body)
			objects[r.URL.Path] = body
			w.WriteHeader(http.StatusOK)
		case http.MethodGet:
			if r.URL.Query().Get("list-type") == "2" {
				_, _ = w.Write([]byte(`<ListBucketResult><IsTruncated>false</IsTruncated><Contents><Key>ada/v1/format.json</Key><Size>2</Size></Contents></ListBucketResult>`))
				return
			}
			_, _ = w.Write(objects[r.URL.Path])
		case http.MethodDelete:
			delete(objects, r.URL.Path)
			w.WriteHeader(http.StatusNoContent)
		}
	}))
	defer storage.Close()
	core := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "Bearer access", r.Header.Get("Authorization"))
		var input coreapi.PresignRequest
		require.NoError(t, json.NewDecoder(r.Body).Decode(&input))
		method := map[string]string{"write": http.MethodPut, "read": http.MethodGet, "delete": http.MethodDelete, "list": http.MethodGet}[input.Operation]
		url := storage.URL + "/" + input.ObjectKey
		if input.Operation == "list" {
			url = storage.URL + "/?list-type=2"
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"url": url, "method": method, "object_key": "ada/" + input.ObjectKey}})
	}))
	defer core.Close()
	store := New(stubSession{token: "access", core: core.URL}, coreapi.NewClient(core.Client()), core.Client())
	require.NoError(t, store.Put(context.Background(), "v1/format.json", []byte("{}")))
	got, err := store.Get(context.Background(), "v1/format.json")
	require.NoError(t, err)
	require.Equal(t, []byte("{}"), got)
	listed, err := store.List(context.Background(), "v1/", "")
	require.NoError(t, err)
	require.Equal(t, "v1/format.json", listed[0].Key)
	require.NoError(t, store.Delete(context.Background(), "v1/format.json"))
	require.NoError(t, store.Flush(context.Background(), "sync"))
}

func TestCloudStoreRequiresSessionAndQuota(t *testing.T) {
	store := New(stubSession{err: cloudaccount.ErrSignedOut}, coreapi.NewClient(nil), nil)
	require.ErrorIs(t, store.Put(context.Background(), "v1/format.json", []byte("x")), ErrSignedOut)
	core := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"code":"sync:quota"}`))
	}))
	defer core.Close()
	full := New(stubSession{token: "access", core: core.URL}, coreapi.NewClient(core.Client()), core.Client())
	require.ErrorIs(t, full.Put(context.Background(), "v1/blobs/abc", []byte("x")), ErrQuota)
}
