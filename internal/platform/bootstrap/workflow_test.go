package bootstrap

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"dotnote/internal/domain"
	"dotnote/internal/platform/config"
	"dotnote/internal/usecases/agent/core"
)

func TestAgentReadsLinkedSectionAndConfirmsFolderSync(t *testing.T) {
	profile := t.TempDir()
	folder := t.TempDir()
	ctx := New(config.Profile{Dir: profile})
	t.Cleanup(func() { _ = ctx.Close() })
	book := "book-spec"
	if err := testLibrary(ctx).AddNotebook(domain.Notebook{ID: book, Name: "Specs"}); err != nil {
		t.Fatal(err)
	}
	noteID := "a0000000-0000-4000-8000-000000000010"
	body := "# Plan\n\n## Deploy\nRun migrations\n"
	if err := testLibrary(ctx).CreateNote(domain.Note{ID: noteID, NotebookID: &book, Title: "Spec", Body: body, Tags: []string{}, Status: "Active"}); err != nil {
		t.Fatal(err)
	}
	if _, err := ctx.FolderSync.Enable(folder, book, nil); err != nil {
		t.Fatal(err)
	}
	svc := ctx.Agents
	if _, err := svc.Configure(true, []string{book}, true, nil); err != nil {
		t.Fatal(err)
	}
	session := svc.NewSession()
	if _, err := svc.Dispatch(session, "hello", map[string]any{"name": "pi"}); err != nil {
		t.Fatal(err)
	}
	link := "[Spec › Deploy](dotnote:" + noteID + "#deploy)"
	read, err := svc.Dispatch(session, "read_note", map[string]any{"noteId": link})
	if err != nil {
		t.Fatal(err)
	}
	result := read.(map[string]any)
	fragment, ok := result["fragment"].(core.Fragment)
	if !ok || fragment.Kind != "heading" || !strings.Contains(fragment.Text, "Run migrations") {
		t.Fatalf("unexpected fragment %v", result["fragment"])
	}
	version, _ := result["version"].(string)
	path := filepath.Join(folder, "Spec.md")
	if _, err := svc.Dispatch(session, "sync_note", map[string]any{"noteId": noteID, "version": version}); err != nil {
		t.Fatal(err)
	}
	written, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(written), "Run migrations") {
		t.Fatalf("written=%q err=%v", written, err)
	}
	if _, err := svc.Configure(false, nil, false, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Dispatch(session, "sync_note", map[string]any{"noteId": noteID, "version": version}); err == nil {
		t.Fatal("revoked session confirmed sync")
	}
}

func TestAgentSyncRefusesUnsharedChildAndUnclearBinding(t *testing.T) {
	ctx := New(config.Profile{Dir: t.TempDir()})
	t.Cleanup(func() { _ = ctx.Close() })
	parent, child := "book-parent", "book-child"
	for _, book := range []domain.Notebook{{ID: parent, Name: "Parent"}, {ID: child, Name: "Child", ParentID: &parent}} {
		if err := testLibrary(ctx).AddNotebook(book); err != nil {
			t.Fatal(err)
		}
	}
	noteID := "a0000000-0000-4000-8000-000000000011"
	if err := testLibrary(ctx).CreateNote(domain.Note{ID: noteID, NotebookID: &child, Title: "Spec", Body: "body", Tags: []string{}, Status: "Active"}); err != nil {
		t.Fatal(err)
	}
	svc := ctx.Agents
	share := func(books ...string) {
		t.Helper()
		if _, err := svc.Configure(true, books, true, nil); err != nil {
			t.Fatal(err)
		}
	}
	share(parent)
	session := svc.NewSession()
	call := func(tool string, input map[string]any) (any, error) { return svc.Dispatch(session, tool, input) }
	if _, err := call("sync_note", map[string]any{"noteId": noteID, "version": "x"}); err == nil {
		t.Fatal("uninitialized session accepted")
	}
	if _, err := call("hello", map[string]any{"name": "agent"}); err != nil {
		t.Fatal(err)
	}
	if _, err := call("read_note", map[string]any{"noteId": noteID}); err == nil {
		t.Fatal("child note read through the parent")
	}
	if _, err := call("propose_create_note", map[string]any{"notebookId": child, "title": "New", "body": "x"}); err == nil {
		t.Fatal("proposal accepted in an unshared child")
	}
	share(child)
	read, err := call("read_note", map[string]any{"noteId": noteID})
	if err != nil {
		t.Fatal(err)
	}
	version := read.(map[string]any)["version"]
	share(parent)
	if _, err := call("sync_note", map[string]any{"noteId": noteID, "version": version}); err == nil {
		t.Fatal("unshared child synchronized")
	}
	share(child)
	sync := map[string]any{"noteId": noteID, "version": version}
	if _, err := call("sync_note", sync); err == nil {
		t.Fatal("synchronized without a binding")
	}
	for _, id := range []string{parent, child} {
		if _, err := ctx.FolderSync.Enable(t.TempDir(), id, nil); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := call("sync_note", sync); err == nil {
		t.Fatal("ambiguous binding accepted")
	}
	if _, err := ctx.FolderSync.Disable(parent); err != nil {
		t.Fatal(err)
	}
	if _, err := call("sync_note", sync); err != nil {
		t.Fatal(err)
	}
	if _, err := ctx.FolderSync.Disable(child); err != nil {
		t.Fatal(err)
	}
	if _, err := call("sync_note", sync); err == nil {
		t.Fatal("removed binding confirmed")
	}
}

func TestAgentSavesSpecThenConfirmsSync(t *testing.T) {
	ctx := New(config.Profile{Dir: t.TempDir()})
	t.Cleanup(func() { _ = ctx.Close() })
	folder := t.TempDir()
	book := "book-spec"
	if err := testLibrary(ctx).AddNotebook(domain.Notebook{ID: book, Name: "Specs"}); err != nil {
		t.Fatal(err)
	}
	if _, err := ctx.FolderSync.Enable(folder, book, nil); err != nil {
		t.Fatal(err)
	}
	svc := ctx.Agents
	configure := func(direct bool) {
		t.Helper()
		if _, err := svc.Configure(true, []string{book}, true, nil, direct); err != nil {
			t.Fatal(err)
		}
	}
	configure(false)
	session := svc.NewSession()
	call := func(tool string, input map[string]any) (map[string]any, error) {
		out, err := svc.Dispatch(session, tool, input)
		if err != nil {
			return nil, err
		}
		result, _ := out.(map[string]any)
		return result, nil
	}
	syncNote := func(id string) (map[string]any, error) {
		t.Helper()
		read, err := call("read_note", map[string]any{"noteId": id})
		if err != nil {
			t.Fatal(err)
		}
		return call("sync_note", map[string]any{"noteId": id, "version": read["version"]})
	}
	if _, err := call("hello", map[string]any{"name": "pi"}); err != nil {
		t.Fatal(err)
	}

	queued, err := call("propose_create_note", map[string]any{"notebookId": book, "title": "Proposed", "body": "# Proposed\n"})
	if err != nil || queued["status"] != "pending" {
		t.Fatalf("proposal %v %v", queued, err)
	}
	if _, err := call("create_note", map[string]any{"notebookId": book, "title": "No", "body": "x"}); err == nil {
		t.Fatal("direct write without opt-in")
	}
	if _, err := os.Stat(filepath.Join(folder, "Proposed.md")); err == nil {
		t.Fatal("pending proposal reached the folder")
	}
	proposal, err := svc.Claim(queued["proposalId"].(string))
	if err != nil {
		t.Fatal(err)
	}
	accepted := "a0000000-0000-4000-8000-000000000012"
	if err := testLibrary(ctx).CreateNote(domain.Note{ID: accepted, NotebookID: &book, Title: proposal.Title, Body: proposal.After, Tags: []string{}, Status: "Active"}); err != nil {
		t.Fatal(err)
	}
	if err := svc.Finish(proposal.ID, "accepted", accepted); err != nil {
		t.Fatal(err)
	}

	configure(true)
	session = svc.NewSession()
	if _, err := call("hello", map[string]any{"name": "pi"}); err != nil {
		t.Fatal(err)
	}
	created, err := call("create_note", map[string]any{"notebookId": book, "title": "Direct", "body": "# Direct\n"})
	if err != nil {
		t.Fatal(err)
	}
	direct, _ := created["id"].(string)
	for id, name := range map[string]string{accepted: "Proposed", direct: "Direct"} {
		result, err := syncNote(id)
		if err != nil || result["status"] != "synchronized" || result["relativePath"] != name+".md" {
			t.Fatalf("%s: %v %v", name, result, err)
		}
		if written, err := os.ReadFile(filepath.Join(folder, name+".md")); err != nil || string(written) != "# "+name+"\n" {
			t.Fatalf("%s written %q %v", name, written, err)
		}
		if _, err := syncNote(id); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(folder, "Direct.md"), []byte("edited outside"), 0600); err != nil {
		t.Fatal(err)
	}
	if result, err := syncNote(direct); err == nil {
		t.Fatalf("conflict confirmed: %v", result)
	}
}
