package attachments

import (
	"os"
	"path/filepath"
	"testing"
)

func TestListReturnsRegularAttachmentFiles(t *testing.T) {
	dir := t.TempDir()
	store := New(dir).(*Store)
	id, _, err := store.Add("shot.png", []byte{137, 80, 78, 71, 13, 10, 26, 10, 0, 0, 0, 13, 73, 72, 68, 82, 0, 0, 0, 1, 0, 0, 0, 1, 8, 6, 0, 0, 0, 31, 21, 196, 137})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "attachments", "notes.txt"), []byte("no"), 0o600); err != nil {
		t.Fatal(err)
	}
	files, err := store.List()
	if err != nil || len(files) != 1 || files[0].ID != id || files[0].Modified.IsZero() {
		t.Fatalf("list %+v %v", files, err)
	}
}
