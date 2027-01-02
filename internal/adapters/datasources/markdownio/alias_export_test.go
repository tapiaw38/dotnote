package markdownio

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"dotnote/internal/domain"
)

type aliasExportStore struct {
	data map[string][]byte
	real map[string]string
}

func (s aliasExportStore) Resolve(id string) (string, bool, error) {
	if stored, ok := s.real[id]; ok {
		return stored, true, nil
	}
	return id, false, nil
}

func (s aliasExportStore) Read(id string) ([]byte, error) {
	data, ok := s.data[id]
	if !ok {
		return nil, os.ErrNotExist
	}
	return data, nil
}

func TestMarkdownExportUsesAliasedJPEG(t *testing.T) {
	source := strings.Repeat("c", 64) + ".png"
	stored := strings.Repeat("d", 64) + ".jpg"
	dir := t.TempDir()
	file := filepath.Join(dir, "note.md")
	result, err := NewExporter(aliasExportStore{data: map[string][]byte{stored: []byte("JPEG")}, real: map[string]string{source: stored}}).ExportSingle(file, domain.Note{Title: "Note", Body: "![shot](dotnote-asset:" + source + ")"})
	if err != nil || result.Attachments != 1 {
		t.Fatalf("%+v %v", result, err)
	}
	body, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), stored) || strings.Contains(string(body), source) {
		t.Fatalf("export kept original name: %s", body)
	}
}
