package bootstrap

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"dotnote/internal/domain"
)

func (f *linkFixture) link() (book, noteID string) {
	f.t.Helper()
	id := f.propose(f.project)
	if _, err := f.svc.Approve(id); err != nil {
		f.t.Fatal(err)
	}
	book = f.call("proposal_status", map[string]any{"proposalId": id})["notebookId"].(string)
	noteID = f.call("search_notes", map[string]any{"notebookId": book})["notes"].([]map[string]any)[0]["id"].(string)
	return book, noteID
}

func (f *linkFixture) syncNote(noteID string) error {
	f.t.Helper()
	read := f.call("read_note", map[string]any{"noteId": noteID})
	_, err := f.try("sync_note", map[string]any{"noteId": noteID, "version": read["version"]})
	return err
}

func TestAgentMovesAPausedFolderLink(t *testing.T) {
	f := newLinkFixture(t)
	book, noteID := f.link()
	f.configure(true, true, f.svc.Get().Books...)
	f.connect()
	archived := f.project + "-archived"
	move := map[string]any{"folder": archived, "notebookId": book}
	f.write(filepath.Join(filepath.Dir(f.project), "elsewhere", "x.md"), "x")
	if _, err := f.try("propose_link_folder", map[string]any{"folder": filepath.Join(filepath.Dir(f.project), "elsewhere"), "notebookId": book}); err == nil || !strings.Contains(err.Error(), "already linked") {
		t.Fatalf("working link: %v", err)
	}
	if err := os.Rename(f.project, archived); err != nil {
		t.Fatal(err)
	}
	if err := f.syncNote(noteID); err == nil || !strings.Contains(err.Error(), "propose_link_folder") || !strings.Contains(err.Error(), book) || strings.Contains(err.Error(), f.project) {
		t.Fatalf("paused sync: %v", err)
	}
	for _, folder := range []string{f.home, f.profile, "/etc", filepath.Join(f.home, ".config"), "relative", f.project} {
		if _, err := f.try("propose_link_folder", map[string]any{"folder": folder, "notebookId": book}); err == nil {
			t.Errorf("accepted %s", folder)
		}
	}
	if _, err := f.try("propose_link_folder", map[string]any{"folder": archived, "notebookId": unshared}); err == nil {
		t.Fatal("unshared notebook")
	}
	before := f.snapshot()
	proposed := f.call("propose_link_folder", move)
	if proposed["kind"] != "relink" || proposed["matched"] != 2 || proposed["known"] != 2 {
		t.Fatalf("proposal %v", proposed)
	}
	for _, value := range proposed {
		if value == f.project {
			t.Fatal("the previous path was given to the agent")
		}
	}
	id := proposed["proposalId"].(string)
	if f.snapshot() != before {
		t.Fatal("proposing changed something")
	}
	review, err := f.svc.Review(id)
	if err != nil || review.Kind != "relink" || review.Link.Relink.Previous != f.project || review.Link.Folder != archived {
		t.Fatalf("review %+v %v", review.Link, err)
	}
	if _, err := f.svc.Accept(id); err == nil {
		t.Fatal("accepted as a note change")
	}
	result, err := f.svc.Approve(id)
	if err != nil || result.NotebookID != book || result.Conflicts != 0 || result.Imported != 0 {
		t.Fatalf("approve %+v %v", result, err)
	}
	if f.status(id) != "approved" {
		t.Fatal(f.status(id))
	}
	f.configure(true, true, f.svc.Get().Books...)
	f.connect()
	if err := f.syncNote(noteID); err != nil {
		t.Fatal(err)
	}
	if binding, ok := f.app.FolderSync.Binding(book); !ok || binding.Folder != archived {
		t.Fatalf("binding %+v", binding)
	}
}

func TestAgentRelinkRevalidatesOnApproval(t *testing.T) {
	for name, change := range map[string]func(f *linkFixture, book, archived string){
		"old folder is back": func(f *linkFixture, _, archived string) { f.write(filepath.Join(f.project, "design.md"), "back") },
		"proposals off":      func(f *linkFixture, book, _ string) { f.configure(false, false, book) },
		"notebook unshared":  func(f *linkFixture, _, _ string) { f.configure(true, false, unshared) },
		"new folder gone": func(f *linkFixture, _, archived string) {
			if err := os.RemoveAll(archived); err != nil {
				f.t.Fatal(err)
			}
		},
		"unshared child inside": func(f *linkFixture, book, _ string) {
			parent := book
			if err := testLibrary(f.app).AddNotebook(domain.Notebook{ID: "book-secret", Name: "Secret", ParentID: &parent}); err != nil {
				f.t.Fatal(err)
			}
		},
		"link disabled": func(f *linkFixture, book, _ string) {
			if _, err := f.app.FolderSync.Disable(book); err != nil {
				f.t.Fatal(err)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			f := newLinkFixture(t)
			book, _ := f.link()
			archived := f.project + "-archived"
			if err := os.Rename(f.project, archived); err != nil {
				t.Fatal(err)
			}
			id := f.call("propose_link_folder", map[string]any{"folder": archived, "notebookId": book})["proposalId"].(string)
			change(f, book, archived)
			before := f.snapshot()
			if _, err := f.svc.Approve(id); err == nil {
				t.Fatal("approved")
			}
			if f.snapshot() != before {
				t.Fatalf("changed:\n%s\n%s", before, f.snapshot())
			}
		})
	}
}
