package bootstrap

import (
	"dotnote/internal/platform/fsutil/fsutiltest"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"dotnote/internal/domain"
	"dotnote/internal/platform/config"
	"dotnote/internal/usecases/agent/bridge"
)

const (
	shared   = "book-shared"
	child    = "book-child"
	unshared = "book-unshared"
)

type linkFixture struct {
	t                      *testing.T
	app                    *Context
	svc                    *bridge.Service
	session                string
	home, profile, project string
}

func newLinkFixture(t *testing.T) *linkFixture {
	t.Helper()
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	f := &linkFixture{t: t, home: filepath.Join(base, "home"), profile: filepath.Join(base, "profile"), project: filepath.Join(base, "home", "project")}
	f.write(filepath.Join(f.project, "design.md"), "# Design\n")
	f.write(filepath.Join(f.project, "specs", "one", "spec.md"), "# One\n")
	f.write(filepath.Join(f.profile, "keep"), "")
	t.Setenv("HOME", f.home)
	t.Setenv("USERPROFILE", f.home)
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("XDG_DATA_HOME", "")
	f.app = New(config.Profile{Dir: f.profile})
	t.Cleanup(func() { _ = f.app.Close() })
	parent := shared
	for _, book := range []domain.Notebook{{ID: shared, Name: "dotnote"}, {ID: child, Name: "Existing", ParentID: &parent}, {ID: unshared, Name: "Private"}} {
		if err := testLibrary(f.app).AddNotebook(book); err != nil {
			t.Fatal(err)
		}
	}
	f.svc = f.app.Agents
	f.configure(true, false, shared)
	f.connect()
	return f
}

func (f *linkFixture) write(path, body string) {
	f.t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		f.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0600); err != nil {
		f.t.Fatal(err)
	}
}

func (f *linkFixture) configure(writes, direct bool, books ...string) {
	f.t.Helper()
	if _, err := f.svc.Configure(true, books, writes, nil, direct); err != nil {
		f.t.Fatal(err)
	}
}

func (f *linkFixture) connect() {
	f.t.Helper()
	f.session = f.svc.NewSession()
	f.call("hello", map[string]any{"name": "agent"})
}

func (f *linkFixture) try(tool string, input map[string]any) (map[string]any, error) {
	out, err := f.svc.Dispatch(f.session, tool, input)
	if err != nil {
		return nil, err
	}
	result, _ := out.(map[string]any)
	return result, nil
}

func (f *linkFixture) call(tool string, input map[string]any) map[string]any {
	f.t.Helper()
	result, err := f.try(tool, input)
	if err != nil {
		f.t.Fatalf("%s: %v", tool, err)
	}
	return result
}

func (f *linkFixture) propose(folder string) string {
	f.t.Helper()
	return f.call("propose_link_folder", map[string]any{"folder": folder, "parentNotebookId": shared, "name": "specs"})["proposalId"].(string)
}

func (f *linkFixture) status(id string) string {
	f.t.Helper()
	return f.call("proposal_status", map[string]any{"proposalId": id})["status"].(string)
}

func (f *linkFixture) snapshot() string {
	f.t.Helper()
	data, err := testLibrary(f.app).LoadLibrary()
	if err != nil {
		f.t.Fatal(err)
	}
	ids := []string{}
	for _, book := range data.Notebooks {
		ids = append(ids, book.ID)
	}
	for _, note := range data.Notes {
		ids = append(ids, note.ID+":"+note.Body)
	}
	config, _ := os.ReadFile(filepath.Join(f.profile, "folder-sync.json"))
	books := f.svc.Get().Books
	encoded, _ := json.Marshal([]any{ids, string(config), len(books)})
	return string(encoded)
}

func TestAgentLinkRejectsUnsafeRequests(t *testing.T) {
	f := newLinkFixture(t)
	base := filepath.Dir(f.home)
	hidden := filepath.Join(f.home, ".config", "tool")
	f.write(filepath.Join(hidden, "a.md"), "secret")
	f.write(filepath.Join(f.profile, "inside", "a.md"), "profile")
	links := map[string]string{"to-home": f.home, "to-hidden": hidden, "to-profile": f.profile}
	for name, target := range links {
		fsutiltest.Symlink(t, target, filepath.Join(base, name))
		links[name] = filepath.Join(base, name)
		t.Cleanup(func() { _ = os.Remove(filepath.Join(base, name)) })
	}
	linked := filepath.Join(base, "linked", "inner")
	f.write(filepath.Join(linked, "a.md"), "linked")
	other := "book-linked"
	if err := testLibrary(f.app).AddNotebook(domain.Notebook{ID: other, Name: "Linked"}); err != nil {
		t.Fatal(err)
	}
	if _, err := f.app.FolderSync.Enable(linked, other, nil); err != nil {
		t.Fatal(err)
	}
	folders := []string{
		"project", filepath.Join(base, "missing"), filepath.Join(f.project, "design.md"), "/", base, f.home, "/etc", "/usr/share",
		f.profile, filepath.Join(f.profile, "inside"), hidden, links["to-home"], links["to-hidden"], links["to-profile"],
		linked, filepath.Dir(linked), filepath.Join(f.project, "bad\u202ename"),
	}
	for _, folder := range folders {
		if _, err := f.try("propose_link_folder", map[string]any{"folder": folder, "parentNotebookId": shared, "name": "specs"}); err == nil {
			t.Errorf("accepted folder %q", folder)
		}
	}
	for name, input := range map[string]map[string]any{
		"unshared notebook":   {"notebookId": unshared},
		"unshared child":      {"notebookId": child},
		"child of unshared":   {"parentNotebookId": unshared, "name": "x"},
		"no target":           {},
		"both targets":        {"notebookId": shared, "parentNotebookId": shared, "name": "x"},
		"name without parent": {"notebookId": shared, "name": "x"},
		"parent without name": {"parentNotebookId": shared},
		"slash":               {"parentNotebookId": shared, "name": "a/b"},
		"dot":                 {"parentNotebookId": shared, "name": ".git"},
		"long":                {"parentNotebookId": shared, "name": strings.Repeat("x", 81)},
		"taken name":          {"parentNotebookId": shared, "name": "existing"},
	} {
		input["folder"] = f.project
		if _, err := f.try("propose_link_folder", input); err == nil {
			t.Errorf("accepted %s", name)
		}
	}
	f.configure(true, false, shared, child, other)
	f.connect()
	nested, parent := "book-nested", other
	if err := testLibrary(f.app).AddNotebook(domain.Notebook{ID: nested, Name: "Nested", ParentID: &parent}); err != nil {
		t.Fatal(err)
	}
	f.configure(true, false, shared, other, nested)
	f.connect()
	for name, input := range map[string]map[string]any{
		"linked": {"notebookId": other}, "under linked": {"notebookId": nested}, "new under linked": {"parentNotebookId": other, "name": "x"},
	} {
		input["folder"] = f.project
		if _, err := f.try("propose_link_folder", input); err == nil {
			t.Errorf("accepted %s notebook", name)
		}
	}
	if _, err := f.app.FolderSync.Disable(other); err != nil {
		t.Fatal(err)
	}
	if _, err := f.app.FolderSync.Enable(linked, nested, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := f.try("propose_link_folder", map[string]any{"folder": f.project, "notebookId": other}); err == nil {
		t.Error("accepted the parent of a linked notebook")
	}
	f.configure(false, false, shared)
	f.connect()
	if _, err := f.try("propose_link_folder", map[string]any{"folder": f.project, "parentNotebookId": shared, "name": "specs"}); err == nil {
		t.Error("read-only connection proposed")
	}
	f.session = f.svc.NewSession()
	if _, err := f.try("propose_link_folder", map[string]any{"folder": f.project, "parentNotebookId": shared, "name": "specs"}); err == nil {
		t.Error("uninitialized session proposed")
	}
	if pending := f.svc.Get().Pending; len(pending) != 0 {
		t.Fatalf("rejected requests queued: %v", pending)
	}
}

func TestAgentLinkNeedsApprovalAndAppliesOnce(t *testing.T) {
	f := newLinkFixture(t)
	other := filepath.Join(filepath.Dir(f.home), "other")
	f.write(filepath.Join(other, "kept.md"), "kept")
	if _, err := f.app.FolderSync.Enable(other, unshared, nil); err != nil {
		t.Fatal(err)
	}
	otherBinding := f.app.FolderSync.Status()[0]
	f.configure(true, true, shared)
	f.connect()
	_, err := f.try("sync_note", map[string]any{"noteId": "nope", "version": "x"})
	if err == nil {
		t.Fatal("sync of nothing")
	}
	created := f.call("create_note", map[string]any{"notebookId": shared, "title": "Loose", "body": "x"})
	read := f.call("read_note", map[string]any{"noteId": created["id"]})
	if _, err := f.try("sync_note", map[string]any{"noteId": created["id"], "version": read["version"]}); err == nil || !strings.Contains(err.Error(), "propose_link_folder") {
		t.Fatalf("unhelpful error: %v", err)
	}
	before := f.snapshot()
	id := f.propose(f.project)
	if f.snapshot() != before || f.status(id) != "pending" {
		t.Fatal("proposing changed something")
	}
	if _, err := f.try("propose_link_folder", map[string]any{"folder": f.project, "parentNotebookId": shared, "name": "again"}); err == nil {
		t.Fatal("duplicate proposal queued")
	}
	review, err := f.svc.Review(id)
	if err != nil || review.Link.Folder != f.project || review.Link.Files != 2 || strings.Join(review.Link.Subfolders, ",") != "specs,specs/one" || review.Link.Exports != 0 {
		t.Fatalf("review %+v %v", review.Link, err)
	}
	if _, err := f.svc.Claim(id); err == nil {
		t.Fatal("a link was claimed as a note change")
	}
	if err := f.svc.Finish(id, "accepted", ""); err == nil {
		t.Fatal("a link was accepted without applying it")
	}
	owner := f.session
	f.connect()
	if _, err := f.try("proposal_status", map[string]any{"proposalId": id}); err == nil {
		t.Fatal("another session saw the proposal")
	}
	f.session = owner
	var group sync.WaitGroup
	errs := make([]error, 4)
	for i := range errs {
		group.Add(1)
		go func() {
			defer group.Done()
			_, errs[i] = f.svc.Approve(id)
		}()
	}
	group.Wait()
	applied := 0
	for _, err := range errs {
		if err == nil {
			applied++
		}
	}
	if applied != 1 {
		t.Fatalf("applied %d times: %v", applied, errs)
	}
	result := f.call("proposal_status", map[string]any{"proposalId": id})
	if result["status"] != "approved" || result["imported"] != 2 || result["conflicts"] != 0 {
		t.Fatalf("status %v", result)
	}
	book := result["notebookId"].(string)
	list := f.call("list_notebooks", nil)
	names := map[string]string{}
	for _, b := range list["notebooks"].([]bridge.NotebookOutputData) {
		names[b.Name] = b.ID
	}
	if len(list["notebooks"].([]bridge.NotebookOutputData)) != 4 || names["one"] == "" || names["Existing"] != "" {
		t.Fatalf("shared notebooks %v", names)
	}
	linked := strings.Join(list["linkedNotebookIds"].([]string), ",")
	if !strings.Contains(linked, book) || strings.Contains(linked, shared) || len(list["linkedNotebookIds"].([]string)) != 3 {
		t.Fatalf("linked %q", linked)
	}
	if encoded, _ := json.Marshal(list); strings.Contains(string(encoded), f.project) || strings.Contains(string(encoded), other) {
		t.Fatalf("paths exposed: %s", encoded)
	}
	var noteID string
	found := f.call("search_notes", map[string]any{"notebookId": names["one"]})
	noteID = found["notes"].([]map[string]any)[0]["id"].(string)
	f.write(filepath.Join(f.project, "specs", "one", "spec.md"), "# One, edited outside\n")
	if err := f.app.FolderSync.SyncNow(); err != nil {
		t.Fatal(err)
	}
	read = f.call("read_note", map[string]any{"noteId": noteID})
	if read["body"] != "# One, edited outside\n" {
		t.Fatalf("external edit %q", read["body"])
	}
	f.call("update_note", map[string]any{"noteId": noteID, "version": read["version"], "body": "# One, edited in Dotnote\n"})
	read = f.call("read_note", map[string]any{"noteId": noteID})
	synced := f.call("sync_note", map[string]any{"noteId": noteID, "version": read["version"]})
	if synced["status"] != "synchronized" || synced["relativePath"] != "specs/one/spec.md" {
		t.Fatalf("sync %v", synced)
	}
	if b, _ := os.ReadFile(filepath.Join(f.project, "specs", "one", "spec.md")); string(b) != "# One, edited in Dotnote\n" {
		t.Fatalf("written %q", b)
	}
	for _, binding := range f.app.FolderSync.Status() {
		if binding.NotebookID == unshared && (binding.Folder != otherBinding.Folder || len(binding.Files) != len(otherBinding.Files)) {
			t.Fatalf("another link changed: %+v", binding)
		}
	}
	if len(f.app.FolderSync.Status()) != 2 {
		t.Fatal("unexpected bindings")
	}
}

func TestAgentLinkRevalidatesOnApproval(t *testing.T) {
	cases := map[string]func(f *linkFixture){
		"proposals turned off": func(f *linkFixture) { f.configure(false, false, shared) },
		"notebook unshared":    func(f *linkFixture) { f.configure(true, false, unshared) },
		"bridge disabled": func(f *linkFixture) {
			if _, err := f.svc.Configure(false, nil, false, nil); err != nil {
				f.t.Fatal(err)
			}
		},
		"folder linked meanwhile": func(f *linkFixture) {
			if _, err := f.app.FolderSync.Enable(f.project, unshared, nil); err != nil {
				f.t.Fatal(err)
			}
		},
		"parent linked meanwhile": func(f *linkFixture) {
			if _, err := f.app.FolderSync.Enable(f.t.TempDir(), shared, nil); err != nil {
				f.t.Fatal(err)
			}
		},
		"folder swapped for a link": func(f *linkFixture) {
			if err := os.Rename(f.project, f.project+"-old"); err != nil {
				f.t.Fatal(err)
			}
			fsutiltest.Symlink(f.t, f.project+"-old", f.project)
		},
		"folder removed": func(f *linkFixture) {
			if err := os.RemoveAll(f.project); err != nil {
				f.t.Fatal(err)
			}
		},
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			f := newLinkFixture(t)
			id := f.propose(f.project)
			change(f)
			before := f.snapshot()
			if _, err := f.svc.Approve(id); err == nil {
				t.Fatal("approved")
			}
			if f.snapshot() != before {
				t.Fatalf("changed: %s != %s", f.snapshot(), before)
			}
		})
	}
}

func TestAgentLinkOutcomes(t *testing.T) {
	f := newLinkFixture(t)
	rejected := f.propose(f.project)
	if err := f.svc.Finish(rejected, "rejected", ""); err != nil {
		t.Fatal(err)
	}
	if f.status(rejected) != "rejected" {
		t.Fatal(f.status(rejected))
	}
	if _, err := f.svc.Approve(rejected); err == nil {
		t.Fatal("approved after rejecting")
	}
	failed := f.propose(f.project)
	before := f.snapshot()
	f.write(filepath.Join(f.project, "broken.md"), "\xff\xfe")
	if _, err := f.svc.Approve(failed); err == nil {
		t.Fatal("approved a broken folder")
	}
	if f.snapshot() != before || f.status(failed) != "failed" {
		t.Fatalf("after failure: %s %s", f.status(failed), f.snapshot())
	}
}

func TestAgentLinkExistingNotebookWritesItsNotes(t *testing.T) {
	f := newLinkFixture(t)
	book := shared
	f.configure(true, false, shared, child)
	f.connect()
	if err := testLibrary(f.app).CreateNote(domain.Note{ID: "a0000000-0000-4000-8000-000000000020", NotebookID: &book, Title: "Mine", Body: "mine", Tags: []string{}, Status: "Active"}); err != nil {
		t.Fatal(err)
	}
	if err := testLibrary(f.app).CreateNote(domain.Note{ID: "a0000000-0000-4000-8000-000000000021", NotebookID: &book, Title: "design", Body: "different", Tags: []string{}, Status: "Active"}); err != nil {
		t.Fatal(err)
	}
	id := f.call("propose_link_folder", map[string]any{"folder": f.project, "notebookId": shared})["proposalId"].(string)
	review, err := f.svc.Review(id)
	if err != nil || review.Link.Exports != 1 || review.Link.Name != "" {
		t.Fatalf("review %+v %v", review.Link, err)
	}
	result, err := f.svc.Approve(id)
	if err != nil || result.Conflicts != 1 {
		t.Fatalf("approve %+v %v", result, err)
	}
	for path, want := range map[string]string{"Mine.md": "mine", "design.md": "# Design\n"} {
		if b, _ := os.ReadFile(filepath.Join(f.project, path)); string(b) != want {
			t.Fatalf("%s = %q", path, b)
		}
	}
}

func TestAgentLinkPersistsSharingAcrossRestart(t *testing.T) {
	f := newLinkFixture(t)
	restore := true
	if _, err := f.svc.Configure(true, []string{shared}, true, &restore); err != nil {
		t.Fatal(err)
	}
	f.connect()
	if _, err := f.svc.Approve(f.propose(f.project)); err != nil {
		t.Fatal(err)
	}
	reopened := New(config.Profile{Dir: f.profile})
	defer func() { _ = reopened.Close() }()
	again := reopened.Agents
	state, err := again.RestoreSaved()
	if err != nil || len(state.Books) != 4 {
		t.Fatalf("restored %v %v", state.Books, err)
	}
}

func TestAgentLinkNeverExportsUnsharedNotebooks(t *testing.T) {
	f := newLinkFixture(t)
	book := child
	if err := testLibrary(f.app).CreateNote(domain.Note{ID: "a0000000-0000-4000-8000-000000000030", NotebookID: &book, Title: "Secret", Body: "secret", Tags: []string{}, Status: "Active"}); err != nil {
		t.Fatal(err)
	}
	if _, err := f.try("propose_link_folder", map[string]any{"folder": f.project, "notebookId": shared}); err == nil {
		t.Fatal("proposed to export an unshared notebook")
	}
	f.configure(true, false, shared, child)
	f.connect()
	id := f.call("propose_link_folder", map[string]any{"folder": f.project, "notebookId": shared})["proposalId"].(string)
	f.configure(true, false, shared)
	before := f.snapshot()
	if _, err := f.svc.Approve(id); err == nil {
		t.Fatal("approved")
	}
	if f.snapshot() != before {
		t.Fatal("changed")
	}
	if _, err := os.Stat(filepath.Join(f.project, "Existing", "Secret.md")); err == nil {
		t.Fatal("unshared note written to the folder")
	}
}

func TestAgentLinkApprovalDoesNotDeadlockWithAgentCalls(t *testing.T) {
	for range 25 {
		f := newLinkFixture(t)
		id := f.propose(f.project)
		stop, done := make(chan struct{}), make(chan struct{})
		go func() {
			defer close(done)
			for {
				select {
				case <-stop:
					return
				default:
					_, _ = f.try("search_notes", map[string]any{})
				}
			}
		}()
		approved := make(chan error, 1)
		go func() { _, err := f.svc.Approve(id); approved <- err }()
		select {
		case err := <-approved:
			if err != nil {
				t.Fatal(err)
			}
		case <-time.After(5 * time.Second):
			t.Fatal("approval and an agent call deadlocked")
		}
		close(stop)
		<-done
	}
}

func TestAgentLinkStaysPendingUntilTheUserApprovesIt(t *testing.T) {
	f := newLinkFixture(t)
	before := f.snapshot()
	id := f.propose(f.project)

	steps := map[string]func() error{
		"reading the state":            func() error { f.svc.Get(); return nil },
		"reviewing and closing":        func() error { _, err := f.svc.Review(id); return err },
		"saving the same preferences":  func() error { f.configure(true, false, shared); return nil },
		"synchronizing linked folders": f.app.FolderSync.SyncNow,
	}
	for name, step := range steps {
		if err := step(); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if f.status(id) != "pending" || f.snapshot() != before {
			t.Fatalf("%s applied the link", name)
		}
	}
	if err := f.svc.Finish(id, "rejected", ""); err != nil {
		t.Fatal(err)
	}
	if f.status(id) != "rejected" || f.snapshot() != before {
		t.Fatal("rejecting the link changed something")
	}
}
