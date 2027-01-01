package synccloud

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"dotnote/internal/domain"
)

type testSession struct{ url string }

func (s testSession) AccessToken(context.Context) (string, error) { return "test-token", nil }
func (s testSession) Endpoints() domain.CloudEndpoints            { return domain.CloudEndpoints{CoreURL: s.url} }

func TestControlEndpointsAndCommitBatching(t *testing.T) {
	batchSizes := []int{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-token" {
			t.Error("missing bearer")
		}
		switch r.URL.Path {
		case "/sync/library":
			if r.Method == http.MethodGet {
				_, _ = fmt.Fprint(w, `{"code":"sync:library:not-found"}`)
				return
			}
			_, _ = fmt.Fprint(w, `{"data":{"library_id":"library","key_id":"key"}}`)
		case "/sync/changes":
			_, _ = fmt.Fprint(w, `{"data":{"changes":[],"next":3,"has_more":false}}`)
		case "/sync/commit":
			var body struct {
				Changes []Change `json:"changes"`
			}
			if json.NewDecoder(r.Body).Decode(&body) != nil {
				t.Error("bad body")
			}
			batchSizes = append(batchSizes, len(body.Changes))
			_, _ = fmt.Fprint(w, `{"data":{"results":[]}}`)
		}
	}))
	defer server.Close()
	client := NewHTTPClient(testSession{server.URL}, server.Client())
	if _, err := client.CreateLibrary(context.Background(), Library{LibraryID: "library"}); err != nil {
		t.Fatal(err)
	}
	if err := client.DeleteLibrary(context.Background(), "library"); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Changes(context.Background(), "library", 3); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Commit(context.Background(), "library", make([]Change, 201)); err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(batchSizes) != "[100 100 1]" {
		t.Fatal(batchSizes)
	}
}

func TestCoreStatusClassification(t *testing.T) {
	for _, tc := range []struct {
		code string
		want error
	}{
		{"sync:library:not-found", ErrLibraryMissing}, {"sync:library:mismatch", ErrLibraryMismatch},
		{"sync:library:exists", ErrLibraryExists}, {"sync:quota", ErrQuota},
		{"sync:access:free-ended", ErrFreeEnded}, {"sync:access:expired", ErrPlan},
		{"sync:access:forbidden", ErrPlan}, {"sync:object:invalid", ErrObjectInvalid},
		{"sync:object:not-found", ErrObjectMissing}, {"sync:request:invalid", ErrObjectInvalid},
		{"sync:request:too-large", ErrObjectInvalid},
	} {
		got := mapStatus(403, []byte(fmt.Sprintf(`{"code":%q}`, tc.code)))
		if got != tc.want {
			t.Fatalf("%s: %v", tc.code, got)
		}
	}
}
