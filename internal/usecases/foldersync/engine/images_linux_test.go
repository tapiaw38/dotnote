package engine_test

import (
	"path/filepath"
	"syscall"
	"testing"
)

func TestImagesRejectFIFO(t *testing.T) {
	g := newGallery(t)
	if err := syscall.Mkfifo(filepath.Join(g.folder, "docs", "pipe.png"), 0600); err != nil {
		t.Fatal(err)
	}
	g.refused(t, "pipe.png")
}
