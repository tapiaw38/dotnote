package attachments

import (
	"bytes"
	"dotnote/internal/domain"
	"dotnote/internal/platform/fsutil/fsutiltest"
	"os"
	"path/filepath"
	"testing"
)

var testPNG = []byte{137, 80, 78, 71, 13, 10, 26, 10, 0, 0, 0, 13, 73, 72, 68, 82, 0, 0, 0, 1, 0, 0, 0, 1, 8, 6, 0, 0, 0, 31, 21, 196, 137}

func TestAddDeduplicatesVerifiedRasterAndReadsMedia(t *testing.T) {
	profile := t.TempDir()
	store := &Store{profile: profile}
	id, label, err := store.Add("../photo [a].png", testPNG)
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := store.Add("other.png", testPNG)
	if err != nil || again != id {
		t.Fatalf("dedupe id=%s err=%v", again, err)
	}
	if label != "photo [a].png" {
		t.Fatalf("label=%q", label)
	}
	data, mime, err := store.ReadMedia(id)
	if err != nil || mime != "image/png" || !bytes.Equal(data, testPNG) {
		t.Fatalf("media %s %v", mime, err)
	}
	assertPrivate(t, filepath.Join(profile, "attachments", id))
}
func TestRejectsInvalidIDsSymlinksDamagedAndNonRasterMedia(t *testing.T) {
	profile := t.TempDir()
	store := New(profile)
	if _, err := store.Read("../notes.json"); err == nil {
		t.Fatal("path traversal accepted")
	}
	id, _, err := store.Add("x.txt", []byte("plain text"))
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := store.ReadMedia(id); err == nil {
		t.Fatal("text served as media")
	}
	root := filepath.Join(profile, "attachments")
	bad := id[:64] + ".txt"
	if err := os.Remove(filepath.Join(root, bad)); err != nil {
		t.Fatal(err)
	}
	fsutiltest.Symlink(t, "/etc/hosts", filepath.Join(root, bad))
	if _, err := store.Read(bad); err == nil {
		t.Fatal("symlink read")
	}
	brokenID, _, err := store.Add("a.bin", []byte("bytes"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, brokenID), []byte("modified"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Read(brokenID); err == nil {
		t.Fatal("damaged hash accepted")
	}
}
func TestRejectsOversizedAndSpoofedImages(t *testing.T) {
	store := New(t.TempDir())
	if _, _, err := store.Add("huge.bin", make([]byte, domain.MaxAttachmentBytes+1)); err == nil {
		t.Fatal("oversized attachment accepted")
	}
	id, _, err := store.Add("spoof.png", []byte("not png"))
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Ext(id) != ".bin" {
		t.Fatalf("spoof extension id %q", id)
	}
}
