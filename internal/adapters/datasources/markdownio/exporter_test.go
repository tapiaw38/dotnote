package markdownio

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	attachmentstore "dotnote/internal/adapters/datasources/attachments"
	"dotnote/internal/domain"
)

func TestMarkdownExportOmitsAgentOrigin(t *testing.T) {
	path := filepath.Join(t.TempDir(), "note.md")
	note := domain.Note{Title: "Agent note", Body: "Body", Origin: &domain.NoteOrigin{Client: "origin-agent-marker", Project: "origin-project-marker", Branch: "origin-branch-marker", Commit: "origin-commit-marker", At: 42}}
	_, err := NewExporter(nil).ExportSingle(path, note)
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, marker := range []string{"origin-agent-marker", "origin-project-marker", "origin-branch-marker", "origin-commit-marker"} {
		if strings.Contains(string(data), marker) {
			t.Fatalf("export exposed %q: %s", marker, data)
		}
	}
}

var exportPNG = []byte{137, 80, 78, 71, 13, 10, 26, 10, 0, 0, 0, 13, 73, 72, 68, 82, 0, 0, 0, 1, 0, 0, 0, 1, 8, 6, 0, 0, 0, 31, 21, 196, 137}

func TestExportTreeRewritesAttachmentsButNotCodeAndExcludesTrash(t *testing.T) {
	profile := t.TempDir()
	store := attachmentstore.New(profile)
	id, _, err := store.Add("picture.png", exportPNG)
	ref := "![picture.png](dotnote-asset:" + id + ")"
	if err != nil {
		t.Fatal(err)
	}
	data := &domain.Library{Notebooks: []domain.Notebook{{ID: "root", Name: "Projects"}, {ID: "child", Name: "Writing", ParentID: str("root")}}, Notes: []domain.Note{{ID: "n", NotebookID: str("child"), Title: "Welcome", Body: ref + "\n\n`" + ref + "`", Tags: []string{}, Status: "Active", UpdatedAt: 1}, {ID: "trash", Title: "Trash", Body: "hidden", Tags: []string{}, Status: "Active", UpdatedAt: 1, DeletedAt: float(2)}}}
	parent := t.TempDir()
	result, err := NewExporter(store).ExportTree(parent, data, nil)
	if err != nil {
		t.Fatal(err)
	}
	if result.Count != 1 || result.Attachments != 1 {
		t.Fatalf("result=%+v", result)
	}
	notePath := filepath.Join(result.Folder, "Projects", "Writing", "Welcome.md")
	body, err := os.ReadFile(notePath)
	if err != nil {
		t.Fatal(err)
	}
	content := string(body)
	assetID := strings.TrimSuffix(strings.Split(ref, "dotnote-asset:")[1], ")")
	if !strings.Contains(content, "../../"+assetID+")") {
		t.Fatalf("attachment link not rewritten: %s", content)
	}
	if !strings.Contains(content, "`"+ref+"`") {
		t.Fatalf("code link was rewritten: %s", content)
	}
	if _, err := os.Stat(filepath.Join(result.Folder, "Trash.md")); !os.IsNotExist(err) {
		t.Fatal("Trash was exported")
	}
}
func TestExportSingleAndMissingAttachment(t *testing.T) {
	profile := t.TempDir()
	service := attachmentstore.New(profile)
	id := "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa.png"
	note := domain.Note{ID: "n", Title: "One", Body: "![missing](dotnote-asset:" + id + ")", Tags: []string{}, Status: "Active"}
	file := filepath.Join(t.TempDir(), "note.md")
	result, err := NewExporter(service).ExportSingle(file, note)
	if err != nil {
		t.Fatal(err)
	}
	if result.Count != 1 || result.MissingAttachments != 1 {
		t.Fatalf("result=%+v", result)
	}
	content, err := os.ReadFile(file)
	if err != nil || !strings.Contains(string(content), "dotnote-asset:"+id) {
		t.Fatalf("export=%s err=%v", content, err)
	}
}
func str(s string) *string     { return &s }
func float(v float64) *float64 { return &v }
