package htmlexport

import (
	"context"
	"dotnote/internal/adapters/datasources/documentfiles"
	"dotnote/internal/adapters/datasources/repositories"
	"dotnote/internal/platform/appcontext"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type fakeAttachments struct{ data map[string][]byte }

func (f fakeAttachments) Read(id string) ([]byte, error) {
	if b, ok := f.data[id]; ok {
		return b, nil
	}
	return nil, os.ErrNotExist
}

func TestRenderPageSelfContainedAndLinkRewrite(t *testing.T) {
	id := strings.Repeat("a", 64) + ".png"
	svc := renderer{fakeAttachments{data: map[string][]byte{id: []byte("PNGDATA")}}}
	page := Page{ID: "a0000000-0000-4000-8000-000000000001", Title: "Note", HTML: `<p><img src="/media/` + id + `" alt="x"></p><p><a href="dotnote:a0000000-0000-4000-8000-000000000002#heading">Other</a> and <a href="dotnote:a0000000-0000-4000-8000-000000000003">Missing</a></p>`}
	other := Page{ID: "a0000000-0000-4000-8000-000000000002", Title: "Other", Filename: "other.html"}
	html, err := svc.renderPage(page, []Page{page, other})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(html, "data:image/png;base64,") {
		t.Fatal("image not embedded")
	}
	if !strings.Contains(html, `<a href="other.html#heading">Other</a>`) {
		t.Fatalf("link not rewritten: %s", html)
	}
	if !strings.Contains(html, `<p> and Missing</p>`) && !strings.Contains(html, "and Missing</p>") {
		t.Fatalf("missing link not unwrapped: %s", html)
	}
	if strings.Contains(html, "http://") || strings.Contains(html, "https://") {
		t.Fatal("unexpected external dependency")
	}
	if !strings.Contains(html, "<style>") {
		t.Fatal("CSS not inlined")
	}
	if !strings.Contains(html, ".markdown li:has(> input.md-task-check) { list-style: none; }") {
		t.Fatal("task items keep their bullet")
	}
}

func TestExportNotebookWritesFiles(t *testing.T) {
	dir := t.TempDir()
	usecase := NewExportNotebookHTMLUsecase(appcontext.NewFactory(&repositories.Repositories{Documents: documentfiles.New()}, nil, appcontext.Config{}))
	pages := []Page{
		{ID: "a0000000-0000-4000-8000-000000000001", Title: "One", HTML: "<h1>One</h1>"},
		{ID: "a0000000-0000-4000-8000-000000000002", Title: "Two", HTML: "<h1>Two</h1>"},
	}
	output, appErr := usecase.Execute(context.Background(), ExportNotebookHTMLInput{Folder: dir, Pages: pages})
	if appErr != nil || output.Data != 2 {
		t.Fatalf("output=%+v err=%v", output, appErr)
	}
	data, err := os.ReadFile(filepath.Join(dir, "One.html"))
	if err != nil || !strings.Contains(string(data), "<h1>One</h1>") {
		t.Fatalf("exported file: %v", err)
	}
	raw, _ := json.Marshal(pages)
	if !strings.Contains(string(raw), "Two.html") {
		t.Fatalf("filenames not assigned: %s", raw)
	}
}

func TestRenderPageHTMLSourceExcludesOriginMarkers(t *testing.T) {
	page := Page{ID: "a0000000-0000-4000-8000-000000000001", Title: "Note", HTML: "<p>Body</p>"}
	rendered, err := (renderer{}).renderPage(page, []Page{page})
	if err != nil {
		t.Fatal(err)
	}
	for _, marker := range []string{"origin-agent-marker", "origin-project-marker", "origin-branch-marker", "origin-commit-marker"} {
		if strings.Contains(rendered, marker) {
			t.Fatalf("HTML exposed %q: %s", marker, rendered)
		}
	}
}

func TestRenderPageGolden(t *testing.T) {
	p := Page{ID: "a0000000-0000-4000-8000-000000000001", Title: "Sample", Filename: "sample.html", HTML: "<h1 id=\"dn-heading-hello\">Hello</h1>\n<p>World <a href=\"dotnote:a0000000-0000-4000-8000-000000000002\">Other</a></p>"}
	out, err := renderer{}.renderPage(p, []Page{p, {ID: "a0000000-0000-4000-8000-000000000002", Title: "Other", Filename: "other.html"}})
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "golden", "html-export", "basic.html"))
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != string(want) {
		t.Fatalf("render differs from golden:\n%s", out)
	}
}
