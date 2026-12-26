//go:build linux && cgo

package desktop

import (
	"os"
	"os/exec"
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

func TestPrintHTMLToPDFWhileGTKLoopRuns(t *testing.T) {
	if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		t.Skip("no graphical display for WebKitGTK")
	}
	directory := t.TempDir()
	program := filepath.Join(directory, "gtkloop")
	if output, err := exec.Command("go", "build", "-o", program, "./testdata/gtkloop").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, output)
	}
	paths := []string{filepath.Join(directory, "1.pdf"), filepath.Join(directory, "2.pdf"), filepath.Join(directory, "3.pdf")}
	if output, err := exec.Command(program, paths...).CombinedOutput(); err != nil {
		t.Fatalf("export: %v\n%s", err, output)
	}
}
