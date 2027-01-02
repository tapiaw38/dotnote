package synccloud

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPreferencesAndUnusedRoutes(t *testing.T) {
	var putBody map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/sync/library":
			_, _ = w.Write([]byte(`{"data":{"library_id":"library","compress_images":false}}`))
		case "/sync/preferences":
			if r.Method == http.MethodPut {
				_ = json.NewDecoder(r.Body).Decode(&putBody)
			}
			_, _ = w.Write([]byte(`{"data":{}}`))
		case "/sync/unused":
			if r.Method == http.MethodPut {
				_, _ = w.Write([]byte(`{"data":{"count":1}}`))
				return
			}
			_, _ = w.Write([]byte(`{"data":{"count":1,"bytes":4,"reported_at":9,"items":[{"entity_id":"ab","revision":2,"size_bytes":4,"since":3}]}}`))
		case "/sync/unused/delete":
			_, _ = w.Write([]byte(`{"data":{"deleted":1,"skipped":0,"freed_bytes":4}}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()
	client := NewHTTPClient(testSession{server.URL}, server.Client())
	lib, err := client.GetLibrary(context.Background())
	if err != nil || lib.CompressImages == nil || *lib.CompressImages {
		t.Fatalf("library %+v %v", lib, err)
	}
	enabled, err := client.GetPreferences(context.Background())
	if err != nil || !enabled {
		t.Fatalf("missing preference %v %v", enabled, err)
	}
	if _, err := client.PutPreferences(context.Background(), false); err != nil || putBody["compress_images"] != false {
		t.Fatalf("put %v %#v", err, putBody)
	}
	count, err := client.ReportUnused(context.Background(), "library", []UnusedItem{{EntityID: "ab", Revision: 2, Since: 3}})
	if err != nil || count != 1 {
		t.Fatalf("report %d %v", count, err)
	}
	list, err := client.ListUnused(context.Background())
	if err != nil || list.Count != 1 || list.Items[0].SizeBytes != 4 || list.ReportedAt == nil || *list.ReportedAt != 9 {
		t.Fatalf("list %+v %v", list, err)
	}
	deleted, err := client.DeleteUnused(context.Background(), []UnusedRef{{EntityID: "ab", Revision: 2}})
	if err != nil || deleted.Deleted != 1 || deleted.FreedBytes != 4 {
		t.Fatalf("delete %+v %v", deleted, err)
	}
}

func TestMissingImageRoutesAreUnavailable(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()
	client := NewHTTPClient(testSession{server.URL}, server.Client())
	if _, err := client.GetPreferences(context.Background()); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("preferences %v", err)
	}
	if _, err := client.ListUnused(context.Background()); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("unused %v", err)
	}
}
