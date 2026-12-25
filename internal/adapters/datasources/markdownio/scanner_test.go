package markdownio

import (
	"os"
	"path/filepath"
	"testing"
)

func TestScanMarkdownFileAndNestedFolder(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "Product spec.md")
	if err := os.WriteFile(file, []byte("\ufeff# Requirements\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	scanner := NewScanner()
	single, err := scanner.ScanFile(file)
	if err != nil || single.Files[0].Title != "Product spec" || single.Files[0].Body != "# Requirements\n" {
		t.Fatalf("scan=%+v err=%v", single, err)
	}
	folder := filepath.Join(root, "Projects")
	if err := os.MkdirAll(filepath.Join(folder, "Área"), 0o700); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(folder, "Plan.md"), []byte("# Plan"), 0o600)
	_ = os.WriteFile(filepath.Join(folder, "Área", "Notas.MARKDOWN"), []byte("## Mañana\n"), 0o600)
	_ = os.WriteFile(filepath.Join(folder, ".hidden.md"), []byte("ignored"), 0o600)
	_ = os.WriteFile(filepath.Join(root, "external.md"), []byte("external"), 0o600)
	_ = os.Symlink(filepath.Join(root, "external.md"), filepath.Join(folder, "link.md"))
	_ = os.Symlink(root, filepath.Join(folder, "outside"))
	t.Cleanup(func() {
		_ = os.Remove(filepath.Join(folder, "link.md"))
		_ = os.Remove(filepath.Join(folder, "outside"))
	})
	scanned, err := scanner.ScanFolder(folder)
	if err != nil {
		t.Fatal(err)
	}
	if scanned.Name != "Projects" || len(scanned.Files) != 2 {
		t.Fatalf("scan=%+v", scanned)
	}
	if scanned.Files[0].Title != "Plan" || scanned.Files[1].Sections[0] != "Área" {
		t.Fatalf("files=%+v", scanned.Files)
	}
	if data, err := os.ReadFile(filepath.Join(folder, "Plan.md")); err != nil || string(data) != "# Plan" {
		t.Fatal("source was modified")
	}
}
func TestScanRejectsWrongTypeAndOversizedNote(t *testing.T) {
	root := t.TempDir()
	scanner := NewScanner()
	if _, err := scanner.ScanFile(filepath.Join(root, "bad.txt")); err == nil {
		t.Fatal("wrong extension accepted")
	}
	file := filepath.Join(root, "huge.md")
	if err := os.WriteFile(file, make([]byte, 4<<20+1), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := scanner.ScanFile(file); err == nil {
		t.Fatal("oversized note accepted")
	}
	if _, err := scanner.ScanFolder(file); err == nil {
		t.Fatal("file accepted as folder")
	}
}
