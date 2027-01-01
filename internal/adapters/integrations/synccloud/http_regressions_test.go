package synccloud

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"dotnote/internal/domain"
)

type refreshingSession struct {
	url   string
	count atomic.Int32
}

func (s *refreshingSession) AccessToken(context.Context) (string, error) { return "old", nil }
func (s *refreshingSession) RefreshAccessToken(_ context.Context, old string) (string, error) {
	s.count.Add(1)
	return "fresh", nil
}
func (s *refreshingSession) Endpoints() domain.CloudEndpoints {
	return domain.CloudEndpoints{CoreURL: s.url}
}

func TestCoreUnauthorizedRefreshesOnlyOnce(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Header.Get("Authorization") == "Bearer old" {
			w.WriteHeader(401)
			return
		}
		_, _ = fmt.Fprint(w, `{"data":{"library_id":"lib"}}`)
	}))
	defer srv.Close()
	session := &refreshingSession{url: srv.URL}
	c := NewHTTPClient(session, srv.Client())
	library, err := c.GetLibrary(context.Background())
	if err != nil || library.LibraryID != "lib" || calls.Load() != 2 || session.count.Load() != 1 {
		t.Fatal(library, err)
	}
}

func TestCommitReturnsEarlierResultsOnLaterFailure(t *testing.T) {
	var calls int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls == 2 {
			w.WriteHeader(503)
			return
		}
		_, _ = fmt.Fprint(w, `{"data":{"results":[{"entity_id":"e","status":"accepted","revision":1}]}}`)
	}))
	defer srv.Close()
	c := NewHTTPClient(testSession{srv.URL}, srv.Client())
	result, err := c.Commit(context.Background(), "lib", make([]Change, 101))
	if !errors.Is(err, ErrTemporary) || len(result) != 1 || result[0].Status != "accepted" {
		t.Fatal(result, err)
	}
}

func TestCoreURLChangeAfterTokenDoesNotSendBearerToTheNewHost(t *testing.T) {
	next := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			t.Errorf("new host received %s", r.Header.Get("Authorization"))
		}
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer next.Close()
	seen := ""
	current := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = r.Header.Get("Authorization")
		w.WriteHeader(http.StatusNotFound)
		_, _ = fmt.Fprint(w, `{"code":"sync:library:not-found"}`)
	}))
	defer current.Close()
	session := &switchingSession{url: current.URL, next: next.URL}
	client := NewHTTPClient(session, current.Client())
	library, err := client.GetLibrary(context.Background())
	if err != nil || library != nil {
		t.Fatal(library, err)
	}
	if seen != "Bearer previous-token" {
		t.Fatal(seen)
	}
}

type switchingSession struct {
	url  string
	next string
}

func (s *switchingSession) AccessToken(context.Context) (string, error) {
	s.url = s.next
	return "previous-token", nil
}

func (s *switchingSession) Endpoints() domain.CloudEndpoints {
	return domain.CloudEndpoints{CoreURL: s.url}
}

func TestCoreLibraryNotFoundAndOversize(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/sync/library" {
			w.WriteHeader(404)
			_, _ = fmt.Fprint(w, `{"code":"sync:library:not-found"}`)
			return
		}
		_, _ = fmt.Fprint(w, strings.Repeat("x", maxResponseBytes+1))
	}))
	defer srv.Close()
	c := NewHTTPClient(testSession{srv.URL}, srv.Client())
	if lib, err := c.GetLibrary(context.Background()); err != nil || lib != nil {
		t.Fatal(lib, err)
	}
	if err := c.DeleteLibrary(context.Background(), "id"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Changes(context.Background(), "id", 0); !errors.Is(err, ErrTemporary) {
		t.Fatal(err)
	}
}
