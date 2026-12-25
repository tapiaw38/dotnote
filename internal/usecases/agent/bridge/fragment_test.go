package bridge

import (
	"testing"

	md "dotnote/internal/adapters/markdown"
	"dotnote/internal/domain"
	"dotnote/internal/usecases/agent/core"
)

func TestReadNoteResolvesHeadingAndRangeWithinScope(t *testing.T) {
	book := "book"
	id := "a0000000-0000-4000-8000-000000000002"
	lib := &syncLibrary{lib: &domain.Library{
		Notebooks: []domain.Notebook{{ID: book, Name: "Shared"}},
		Notes:     []domain.Note{{ID: id, NotebookID: &book, Title: "Plan", Body: "# Plan\n\n## Deploy\nRun migrations", Status: "Active", UpdatedAt: 1}},
	}}
	svc := New(lib, &syncSettings{}, "")
	svc.SetOutliner(func(body string) []core.Section {
		out := []core.Section{}
		for _, h := range md.New().Outline(body) {
			out = append(out, core.Section{ID: h.ID, Line: h.Line, Level: h.Level})
		}
		return out
	})
	if _, err := svc.Configure(true, []string{book}, true, nil); err != nil {
		t.Fatal(err)
	}
	session := svc.NewSession()
	if _, err := svc.Dispatch(session, "hello", map[string]any{"name": "agent"}); err != nil {
		t.Fatal(err)
	}
	out, err := svc.Dispatch(session, "read_note", map[string]any{"noteId": "[Plan](dotnote:" + id + "#deploy)"})
	if err != nil {
		t.Fatal(err)
	}
	fragment, ok := out.(map[string]any)["fragment"].(core.Fragment)
	if !ok || fragment.Kind != "heading" || fragment.Text != "## Deploy\nRun migrations" {
		t.Fatalf("fragment=%v", out)
	}
	out, err = svc.Dispatch(session, "read_note", map[string]any{"noteId": "dotnote:" + id + "#L4"})
	if err != nil {
		t.Fatal(err)
	}
	fragment = out.(map[string]any)["fragment"].(core.Fragment)
	if fragment.Text != "Run migrations" {
		t.Fatalf("range=%v", fragment)
	}
	if _, err := svc.Dispatch(session, "read_note", map[string]any{"noteId": "dotnote:" + id + "#missing"}); err == nil {
		t.Fatal("missing heading accepted")
	}
	if _, err := svc.Dispatch(session, "read_note", map[string]any{"noteId": "dotnote:" + id + "#L99"}); err == nil {
		t.Fatal("out-of-range lines accepted")
	}
	if _, err := svc.Configure(false, nil, false, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Dispatch(session, "read_note", map[string]any{"noteId": "dotnote:" + id + "#deploy"}); err == nil {
		t.Fatal("revoked access accepted")
	}
}
