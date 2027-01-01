package synccloud

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

func TestUploadDownloadRenewExpiredURLAndNoBearer(t *testing.T) {
	var mu sync.Mutex
	stored := map[string][]byte{}
	issued := map[string]int{}
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/sync/uploads" || r.URL.Path == "/sync/downloads" {
			if r.Header.Get("Authorization") != "Bearer test-token" {
				t.Error("missing core auth")
			}
			var body struct {
				Objects []struct {
					ObjectID string `json:"object_id"`
				} `json:"objects"`
				IDs []string `json:"object_ids"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Error(err)
				return
			}
			ids := body.IDs
			method := http.MethodGet
			field := "downloads"
			if r.URL.Path == "/sync/uploads" {
				method = http.MethodPut
				field = "uploads"
				for _, o := range body.Objects {
					ids = append(ids, o.ObjectID)
				}
			}
			var urls []map[string]string
			mu.Lock()
			for _, id := range ids {
				issued[method+id]++
				urls = append(urls, map[string]string{"object_id": id, "url": fmt.Sprintf("%s/transfer/%s?attempt=%d", server.URL, id, issued[method+id]), "method": method})
			}
			mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{field: urls}})
			return
		}
		if r.Header.Get("Authorization") != "" {
			t.Error("leaked bearer")
		}
		id := r.URL.Path[len("/transfer/"):]
		if r.URL.Query().Get("attempt") == "1" {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		if r.Method == http.MethodPut {
			var b bytes.Buffer
			_, _ = b.ReadFrom(r.Body)
			stored[id] = b.Bytes()
			w.WriteHeader(http.StatusOK)
			return
		}
		_, _ = w.Write(stored[id])
	}))
	defer server.Close()
	client := NewHTTPClient(testSession{server.URL}, server.Client())
	objects := []Object{{ID: "object", Data: []byte("ciphertext")}}
	if err := client.Upload(context.Background(), "library", objects); err != nil {
		t.Fatal(err)
	}
	got, err := client.Download(context.Background(), "library", []string{"object"})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || !bytes.Equal(got[0].Data, objects[0].Data) {
		t.Fatal("incorrect download")
	}
}
