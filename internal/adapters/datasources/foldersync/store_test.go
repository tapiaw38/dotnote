package foldersync

import (
	"dotnote/internal/platform/fsutil/fsutiltest"
	"path/filepath"
	"testing"
)

func TestWriteNoteRejectsTraversalAndSymlinkParent(t *testing.T) {
	root := t.TempDir()
	if err := New(root).WriteNote(root, "safe/Note.md", "body"); err != nil {
		t.Fatal(err)
	}
	if err := New(root).WriteNote(root, "../escape.md", "x"); err == nil {
		t.Fatal("accepted traversal")
	}
	outside := t.TempDir()
	fsutiltest.Symlink(t, outside, filepath.Join(root, "link"))
	if err := New(root).WriteNote(root, "link/file.md", "x"); err == nil {
		t.Fatal("followed symlink")
	}
}
