package synccloud_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"

	"dotnote/internal/adapters/integrations/synccloud"
	"dotnote/internal/adapters/integrations/synccloud/memory"
	"dotnote/internal/domain"
)

type contractSession struct{ url string }

func (s contractSession) AccessToken(context.Context) (string, error) { return "token", nil }
func (s contractSession) Endpoints() domain.CloudEndpoints {
	return domain.CloudEndpoints{CoreURL: s.url}
}

type fakeCore struct {
	client  *memory.Client
	mu      sync.Mutex
	pending map[string][]byte
	base    string
}

func (f *fakeCore) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if strings.HasPrefix(r.URL.Path, "/object/") {
		id := strings.TrimPrefix(r.URL.Path, "/object/")
		if r.Method == http.MethodPut {
			b, _ := io.ReadAll(r.Body)
			f.mu.Lock()
			f.pending[id] = b
			f.mu.Unlock()
			return
		}
		objects, err := f.client.Download(ctx, r.URL.Query().Get("library_id"), []string{id})
		if err != nil {
			w.WriteHeader(404)
			return
		}
		_, _ = w.Write(objects[0].Data)
		return
	}
	if r.Header.Get("Authorization") != "Bearer token" {
		w.WriteHeader(401)
		return
	}
	respond := func(v any) { _ = json.NewEncoder(w).Encode(map[string]any{"data": v}) }
	fail := func(err error) {
		if err != nil {
			w.WriteHeader(500)
		}
	}
	switch r.URL.Path {
	case "/sync/library":
		switch r.Method {
		case http.MethodGet:
			lib, err := f.client.GetLibrary(ctx)
			if err != nil {
				fail(err)
				return
			}
			if lib == nil {
				w.WriteHeader(404)
				_, _ = fmt.Fprint(w, `{"code":"sync:library:not-found"}`)
				return
			}
			respond(lib)
		case http.MethodPost:
			var lib synccloud.Library
			_ = json.NewDecoder(r.Body).Decode(&lib)
			out, err := f.client.CreateLibrary(ctx, lib)
			if err != nil {
				fail(err)
				return
			}
			respond(out)
		case http.MethodDelete:
			var body struct {
				LibraryID string `json:"library_id"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			if err := f.client.DeleteLibrary(ctx, body.LibraryID); err != nil {
				fail(err)
				return
			}
			respond(map[string]bool{"deleted": true})
		}
	case "/sync/uploads":
		var body struct {
			LibraryID string `json:"library_id"`
			Objects   []struct {
				ID string `json:"object_id"`
			} `json:"objects"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		var urls []map[string]string
		for _, item := range body.Objects {
			urls = append(urls, map[string]string{"object_id": item.ID, "method": "PUT", "url": f.base + "/object/" + item.ID})
		}
		respond(map[string]any{"uploads": urls})
	case "/sync/commit":
		var body struct {
			LibraryID string             `json:"library_id"`
			Changes   []synccloud.Change `json:"changes"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		for _, ch := range body.Changes {
			if ch.Deleted {
				continue
			}
			f.mu.Lock()
			data, ok := f.pending[ch.ObjectID]
			f.mu.Unlock()
			if ok {
				if err := f.client.Upload(ctx, body.LibraryID, []synccloud.Object{{ID: ch.ObjectID, Data: data}}); err != nil {
					fail(err)
					return
				}
				f.mu.Lock()
				delete(f.pending, ch.ObjectID)
				f.mu.Unlock()
			}
		}
		out, err := f.client.Commit(ctx, body.LibraryID, body.Changes)
		if err != nil {
			fail(err)
			return
		}
		respond(map[string]any{"results": out})
	case "/sync/downloads":
		var body struct {
			LibraryID string   `json:"library_id"`
			IDs       []string `json:"object_ids"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		var urls []map[string]string
		for _, id := range body.IDs {
			urls = append(urls, map[string]string{"object_id": id, "method": "GET", "url": f.base + "/object/" + id + "?library_id=" + body.LibraryID})
		}
		respond(map[string]any{"downloads": urls})
	case "/sync/changes":
		after, _ := strconv.ParseInt(r.URL.Query().Get("after"), 10, 64)
		out, err := f.client.Changes(ctx, r.URL.Query().Get("library_id"), after)
		if err != nil {
			fail(err)
			return
		}
		respond(out)
	default:
		w.WriteHeader(404)
	}
}

func TestClientContract(t *testing.T) {
	for _, kind := range []string{"memory", "http"} {
		t.Run(kind, func(t *testing.T) {
			server := memory.NewServer(1000)
			var client synccloud.Client = server.Client()
			if kind == "http" {
				fake := &fakeCore{client: server.Client(), pending: map[string][]byte{}}
				srv := httptest.NewServer(fake)
				defer srv.Close()
				fake.base = srv.URL
				client = synccloud.NewHTTPClient(contractSession{srv.URL}, srv.Client())
			}
			ctx := context.Background()
			lib, err := client.GetLibrary(ctx)
			if err != nil || lib != nil {
				t.Fatal(lib, err)
			}
			_, err = client.CreateLibrary(ctx, synccloud.Library{LibraryID: "library", KeyID: "key"})
			if err != nil {
				t.Fatal(err)
			}
			err = client.Upload(ctx, "library", []synccloud.Object{{ID: "first", Data: []byte("encrypted1")}, {ID: "second", Data: []byte("encrypted2")}})
			if err != nil {
				t.Fatal(err)
			}
			results, err := client.Commit(ctx, "library", []synccloud.Change{{EntityID: "entity", ObjectID: "first"}})
			if err != nil || len(results) != 1 || results[0].Status != "accepted" {
				t.Fatal(results, err)
			}
			results, err = client.Commit(ctx, "library", []synccloud.Change{{EntityID: "entity", ObjectID: "second", BaseRevision: 1}})
			if err != nil || results[0].Revision != 2 {
				t.Fatal(results, err)
			}
			page, err := client.Changes(ctx, "library", 0)
			if err != nil || len(page.Changes) != 1 || page.Next != 2 {
				t.Fatal(page, err)
			}
			objects, err := client.Download(ctx, "library", []string{"first", "second"})
			if err != nil || len(objects) != 2 || string(objects[0].Data) != "encrypted1" {
				t.Fatal(err)
			}
			var many []synccloud.Object
			var changes []synccloud.Change
			var ids []string
			for i := 0; i < 101; i++ {
				id := fmt.Sprintf("object-%03d", i)
				ids = append(ids, id)
				many = append(many, synccloud.Object{ID: id, Data: []byte("x")})
				changes = append(changes, synccloud.Change{EntityID: fmt.Sprintf("entity-%03d", i), ObjectID: id})
			}
			if err := client.Upload(ctx, "library", many); err != nil {
				t.Fatal(err)
			}
			batchResults, err := client.Commit(ctx, "library", changes)
			if err != nil || len(batchResults) != 101 {
				t.Fatal(len(batchResults), err)
			}
			downloads, err := client.Download(ctx, "library", ids)
			if err != nil || len(downloads) != 101 {
				t.Fatal(len(downloads), err)
			}
			if err := client.DeleteLibrary(ctx, "library"); err != nil {
				t.Fatal(err)
			}
		})
	}
}
