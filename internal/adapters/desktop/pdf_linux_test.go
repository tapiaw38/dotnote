//go:build linux && cgo

package desktop

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPrintHTMLToPDF(t *testing.T) {
	if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		t.Skip("no graphical display for WebKitGTK")
	}
	path := filepath.Join(t.TempDir(), "note.pdf")
	err := PrintHTMLToPDF("<html><body><h1>Hello</h1><p>PDF export</p></body></html>", path, "A4")
	if err != nil {
		t.Skipf("WebKitGTK printing unavailable in this environment: %v", err)
	}
	info, err := os.Stat(path)
	if err != nil || info.Size() == 0 {
		t.Fatalf("PDF missing or empty: %v", err)
	}
}
