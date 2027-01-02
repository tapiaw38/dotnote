package assets

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	storeadapter "dotnote/internal/adapters/datasources/attachments"
)

func TestAliasedMediaIsJPEGAndNotCached(t *testing.T) {
	profile := t.TempDir()
	store := storeadapter.New(profile)
	pngBytes := []byte{137, 80, 78, 71, 13, 10, 26, 10, 0, 0, 0, 13, 73, 72, 68, 82, 0, 0, 0, 1, 0, 0, 0, 1, 8, 6, 0, 0, 0, 31, 21, 196, 137}
	source, _, err := store.Add("shot.png", pngBytes)
	if err != nil {
		t.Fatal(err)
	}
	stored, _, err := store.Add("shot.jpg", []byte{0xff, 0xd8, 0xff, 0xd9, 0x00})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(profile, "attachments", source)); err != nil {
		t.Fatal(err)
	}
	handler := NewMediaHandler(store, nil)
	handler.UseAliases(func(id string) (string, bool, error) {
		if id == source {
			return stored, true, nil
		}
		return "", false, nil
	})
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest("GET", "/media/"+source, nil))
	if rec.Code != 200 || rec.Header().Get("Content-Type") != "image/jpeg" || rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("alias %d %s %s", rec.Code, rec.Header().Get("Content-Type"), rec.Header().Get("Cache-Control"))
	}
}
