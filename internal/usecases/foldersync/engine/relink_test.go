package engine_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	foldersyncstore "dotnote/internal/adapters/datasources/foldersync"
	"dotnote/internal/adapters/datasources/markdownio"
	"dotnote/internal/usecases/foldersync/engine"
	"dotnote/internal/usecases/library/librarytest"
)

type relinkFixture struct {
	t                  *testing.T
	s                  *engine.Service
	lib                *librarytest.Service
	files              *faultyFiles
	profile, old, next string
}

func newRelink(t *testing.T, seed map[string]string, only []string) *relinkFixture {
	t.Helper()
	base, _ := filepath.EvalSymlinks(t.TempDir())
	f := &relinkFixture{t: t, profile: t.TempDir(), old: filepath.Join(base, "old"), next: filepath.Join(base, "new")}
	store := librarytest.OpenStore(t, f.profile)
	if err := store.Seed([]byte(`{"notebooks":[{"id":"root","name":"Notes","parentId":null},{"id":"other","name":"Other","parentId":null}],"notes":[]}`)); err != nil {
		t.Fatal(err)
	}
	f.lib = librarytest.New(store)
	f.files = &faultyFiles{Store: foldersyncstore.New(f.profile)}
	f.s = engine.New(f.lib.Repository, markdownio.NewScanner(), f.files, fakeBranchReader{})
	for path, body := range seed {
		write(t, filepath.Join(f.old, path), body)
	}
	if _, err := f.s.Enable(f.old, "root", only); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(f.old, f.next); err != nil {
		t.Fatal(err)
	}
	syncIgnoringErrors(f.s, 2)
	return f
}

func (f *relinkFixture) edit(title, body string) {
	f.t.Helper()
	data, _ := f.lib.LoadLibrary()
	for _, note := range data.Notes {
		if note.Title == title {
			if err := f.lib.UpdateNoteBody(note.ID, body); err != nil {
				f.t.Fatal(err)
			}
			return
		}
	}
	f.t.Fatal("no note", title)
}

func (f *relinkFixture) body(title string) string {
	f.t.Helper()
	data, _ := f.lib.LoadLibrary()
	for _, note := range data.Notes {
		if note.Title == title {
			return note.Body
		}
	}
	return "<missing>"
}

func (f *relinkFixture) snapshot() string {
	f.t.Helper()
	out := content(f.t, filepath.Join(f.profile, "folder-sync.json"))
	data, _ := f.lib.LoadLibrary()
	for _, note := range data.Notes {
		out += "\n" + note.ID + " " + note.Title + " " + note.Body
	}
	for _, book := range data.Notebooks {
		out += "\n" + book.ID
	}
	_ = filepath.WalkDir(f.next, func(path string, entry os.DirEntry, _ error) error {
		out += "\n" + path
		if !entry.IsDir() {
			out += " " + content(f.t, path)
		}
		return nil
	})
	return out
}

func (f *relinkFixture) request(folder string) engine.RelinkRequest {
	return engine.RelinkRequest{NotebookID: "root", Folder: folder}
}

var seed = map[string]string{"a.md": "a", "b.md": "b", "c.md": "c", "sub/d.md": "d"}

func TestRelinkOneSidedEditsAreNotConflicts(t *testing.T) {
	f := newRelink(t, seed, nil)
	f.edit("a", "a in dotnote")
	write(t, filepath.Join(f.next, "b.md"), "b in the folder")
	before := f.snapshot()
	preview, err := f.s.CheckRelink(f.request(f.next))
	if err != nil {
		t.Fatal(err)
	}
	if preview.Known != 4 || preview.Matched != 4 || preview.Updated != 1 || preview.Edited != 1 || preview.Created != 0 || preview.Imported != 0 || preview.Conflicts != 0 || preview.Previous != f.old || preview.Folder != f.next {
		t.Fatalf("preview %+v", preview)
	}
	if f.snapshot() != before {
		t.Fatal("the preview changed something")
	}
	result, err := f.s.Relink(f.request(f.next), nil)
	if err != nil || result.Conflicts != 0 || result.Imported != 0 {
		t.Fatalf("%+v %v", result, err)
	}
	if content(t, filepath.Join(f.next, "a.md")) != "a in dotnote" || f.body("b") != "b in the folder" || noteCount(t, f.lib) != 4 {
		t.Fatal("changes did not reach the other side")
	}
	b := binding(t, f.s, "root")
	if b.State != engine.StateActive || b.Folder != f.next || b.LastError != "" {
		t.Fatalf("binding %+v", b)
	}
	syncTimes(t, f.s, 3)
	if noteCount(t, f.lib) != 4 {
		t.Fatal("duplicated later")
	}
	if _, err := os.Stat(f.old); !os.IsNotExist(err) {
		t.Fatal("old folder recreated")
	}
}

func TestRelinkBothSidesIsOneConflict(t *testing.T) {
	f := newRelink(t, seed, nil)
	f.edit("a", "a in dotnote")
	write(t, filepath.Join(f.next, "a.md"), "a in the folder")
	result, err := f.s.Relink(f.request(f.next), nil)
	if err != nil || result.Conflicts != 1 {
		t.Fatalf("%+v %v", result, err)
	}
	syncTimes(t, f.s, 2)
	if content(t, filepath.Join(f.next, "a.md")) != "a in the folder" || f.body("a") != "a in dotnote" || noteCount(t, f.lib) != 4 || binding(t, f.s, "root").Conflicts != 1 {
		t.Fatal("both versions must be kept")
	}
}

func TestRelinkWarnsAboutTheWrongFolder(t *testing.T) {
	f := newRelink(t, seed, nil)
	wrong := filepath.Join(filepath.Dir(f.next), "wrong")
	write(t, filepath.Join(wrong, "unrelated.md"), "unrelated")
	preview, err := f.s.CheckRelink(f.request(wrong))
	if err != nil {
		t.Fatal(err)
	}
	if preview.Known != 4 || preview.Matched != 0 || preview.Created != 4 || preview.Imported != 1 {
		t.Fatalf("preview %+v", preview)
	}
	if entries, _ := os.ReadDir(wrong); len(entries) != 1 {
		t.Fatal("the preview wrote files")
	}
}

func TestRelinkFollowsMovedFilesByContent(t *testing.T) {
	f := newRelink(t, map[string]string{"a.md": "alpha", "b.md": "beta", "same1.md": "twin", "same2.md": "twin"}, nil)
	rename := func(from, to string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(filepath.Join(f.next, to)), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.Rename(filepath.Join(f.next, from), filepath.Join(f.next, to)); err != nil {
			t.Fatal(err)
		}
	}
	rename("a.md", "renamed/a2.md")
	f.edit("a", "alpha in dotnote")
	preview, err := f.s.CheckRelink(f.request(f.next))
	if err != nil || preview.Matched != 4 || preview.Imported != 0 || preview.Updated != 1 || preview.Created != 0 {
		t.Fatalf("%+v %v", preview, err)
	}
	if _, err := f.s.Relink(f.request(f.next), nil); err != nil {
		t.Fatal(err)
	}
	syncTimes(t, f.s, 3)
	if noteCount(t, f.lib) != 4 || content(t, filepath.Join(f.next, "renamed", "a2.md")) != "alpha in dotnote" {
		t.Fatal("the moved file was not followed")
	}
	g := newRelink(t, map[string]string{"same1.md": "twin", "same2.md": "twin"}, nil)
	for _, name := range []string{"same1", "same2"} {
		if err := os.Rename(filepath.Join(g.next, name+".md"), filepath.Join(g.next, name+"-x.md")); err != nil {
			t.Fatal(err)
		}
	}
	preview, err = g.s.CheckRelink(g.request(g.next))
	if err != nil || preview.Matched != 0 {
		t.Fatalf("guessed between equal files: %+v %v", preview, err)
	}
}

func TestRelinkKeepsTheFileFilter(t *testing.T) {
	f := newRelink(t, seed, []string{"a.md"})
	if _, err := f.s.Relink(f.request(f.next), nil); err != nil {
		t.Fatal(err)
	}
	if b := binding(t, f.s, "root"); strings.Join(b.Only, ",") != "a.md" || noteCount(t, f.lib) != 1 {
		t.Fatalf("filter %v", b.Only)
	}
}

func TestRelinkRefusesAnotherNotebooksFolder(t *testing.T) {
	f := newRelink(t, seed, nil)
	taken := filepath.Join(filepath.Dir(f.next), "taken")
	write(t, filepath.Join(taken, "x.md"), "x")
	if _, err := f.s.Enable(taken, "other", nil); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(taken, "inside", "y.md"), "y")
	before := f.snapshot()
	for _, folder := range []string{taken, filepath.Join(taken, "inside"), filepath.Dir(f.next), "relative", f.old} {
		if _, err := f.s.Relink(f.request(folder), nil); err == nil {
			t.Errorf("accepted %s", folder)
		}
	}
	if _, err := f.s.Relink(engine.RelinkRequest{NotebookID: "nope", Folder: f.next}, nil); err == nil {
		t.Error("relinked an unlinked notebook")
	}
	if f.snapshot() != before || len(f.s.Status()) != 2 {
		t.Fatal("something changed")
	}
}

func TestRelinkIsAllOrNothing(t *testing.T) {
	for _, step := range []string{"read", "write", "commit", "config"} {
		t.Run(step, func(t *testing.T) {
			f := newRelink(t, seed, nil)
			f.edit("a", "a in dotnote")
			write(t, filepath.Join(f.next, "b.md"), "b in the folder")
			if err := os.Remove(filepath.Join(f.next, "c.md")); err != nil {
				t.Fatal(err)
			}
			write(t, filepath.Join(f.next, "extra", "new.md"), "new")
			before := f.snapshot()
			var commit engine.LinkCommit
			switch step {
			case "read":
				f.files.failRead = true
			case "write":
				f.files.writes, f.files.failWrite = 0, 2
			case "commit":
				commit = func([]string) (func(), error) { return nil, errors.New("revoked") }
			case "config":
				f.files.failConfig = true
			}
			if _, err := f.s.Relink(f.request(f.next), commit); err == nil {
				t.Fatal("relinked")
			}
			f.files.failRead, f.files.failWrite = false, 0
			if after := f.snapshot(); after != before {
				t.Fatalf("left behind:\n%s\n---\n%s", before, after)
			}
			if b := binding(t, f.s, "root"); b.Folder != f.old || b.State != engine.StatePaused {
				t.Fatalf("binding %+v", b)
			}
			result, err := f.s.Relink(f.request(f.next), nil)
			if err != nil || result.Imported != 1 || result.Conflicts != 0 || len(result.Created) != 1 {
				t.Fatalf("retry %+v %v", result, err)
			}
		})
	}
}
