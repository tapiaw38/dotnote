package assets

import (
	"errors"
	"net/http/httptest"
	"testing"

	storeadapter "dotnote/internal/adapters/datasources/attachments"
	"dotnote/internal/usecases/foldersync/engine"
)

func TestMediaHandlerServesOnlyValidatedRasterIDs(t *testing.T) {
	profile := t.TempDir()
	store := storeadapter.New(profile)
	id, _, err := store.Add("photo.png", []byte{137, 80, 78, 71, 13, 10, 26, 10, 0, 0, 0, 13, 73, 72, 68, 82, 0, 0, 0, 1, 0, 0, 0, 1, 8, 6, 0, 0, 0, 31, 21, 196, 137})
	if err != nil {
		t.Fatal(err)
	}
	handler := NewMediaHandler(store, nil)
	for _, tc := range []struct {
		path   string
		status int
	}{{"/media/" + id, 200}, {"/media/../../notes.json", 404}, {"/media/", 404}, {"/notes.json", 404}, {"/media/aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa.txt", 404}} {
		req := httptest.NewRequest("GET", tc.path, nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != tc.status {
			t.Fatalf("%s status=%d", tc.path, rec.Code)
		}
		if tc.status == 200 && rec.Header().Get("Content-Type") != "image/png" {
			t.Fatalf("mime=%s", rec.Header().Get("Content-Type"))
		}
	}
	request := httptest.NewRequest("POST", "/media/"+id, nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, request)
	if rec.Code != 404 {
		t.Fatalf("post status=%d", rec.Code)
	}
}

type linkedImages struct{ note, src string }

func (l *linkedImages) NoteImage(note, src string, _ bool) (engine.Image, error) {
	if note != l.note || src != l.src {
		return engine.Image{}, errors.New("no")
	}
	return engine.Image{Data: []byte("png"), Type: "image/png", Version: "1"}, nil
}

func (l *linkedImages) NoteImages(note string) func(string, bool) (engine.Image, error) {
	return func(src string, probe bool) (engine.Image, error) { return l.NoteImage(note, src, probe) }
}

func TestLinkedMediaIsValidatedPerRequestAndNeverCached(t *testing.T) {
	linked := &linkedImages{note: "n1", src: "a b/x.png"}
	handler := NewMediaHandler(storeadapter.New(t.TempDir()), linked)
	get := func(url string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest("GET", url, nil))
		return rec
	}
	rec := get("/linked-media?note=n1&src=a%20b%2Fx.png&v=1")
	if rec.Code != 200 || rec.Header().Get("Cache-Control") != "no-store" || rec.Header().Get("Content-Type") != "image/png" {
		t.Fatalf("%d %v", rec.Code, rec.Header())
	}
	linked.src = "gone"
	if rec := get("/linked-media?note=n1&src=a%20b%2Fx.png&v=1"); rec.Code != 404 {
		t.Fatalf("served again: %d", rec.Code)
	}
}
