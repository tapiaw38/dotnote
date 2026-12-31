package engine_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	foldersyncstore "dotnote/internal/adapters/datasources/foldersync"
	"dotnote/internal/adapters/datasources/markdownio"
	"dotnote/internal/domain"
	"dotnote/internal/usecases/foldersync/engine"
	"dotnote/internal/usecases/library/librarytest"
)

type faultyFiles struct {
	*foldersyncstore.Store
	writes, failWrite int
	failConfig        bool
	failRead          bool
}

func (f *faultyFiles) ReadNote(root, rel string) (string, bool, error) {
	if f.failRead {
		return "", false, errors.New("unreadable")
	}
	return f.Store.ReadNote(root, rel)
}

func (f *faultyFiles) WriteNote(root, rel, body string) error {
	f.writes++
	if f.writes == f.failWrite {
		return errors.New("disk full")
	}
	return f.Store.WriteNote(root, rel, body)
}
func (f *faultyFiles) WriteConfig(b []engine.Binding) error {
	if f.failConfig {
		f.failConfig = false
		return errors.New("config")
	}
	return f.Store.WriteConfig(b)
}

type faultyRepo struct {
	*librarytest.Store
	fail bool
}

func (r *faultyRepo) UpdateLibrary(ctx context.Context, change func(*domain.Library) (bool, error)) error {
	if r.fail {
		return errors.New("library")
	}
	return r.Store.UpdateLibrary(ctx, change)
}

func TestLinkIsAllOrNothing(t *testing.T) {
	for _, step := range []string{"export", "commit", "config", "library"} {
		t.Run(step, func(t *testing.T) {
			profile, folder, other := t.TempDir(), t.TempDir(), t.TempDir()
			folder, _ = filepath.EvalSymlinks(folder)
			store := librarytest.OpenStore(t, profile)
			repo := &faultyRepo{Store: store}
			if err := repo.Seed([]byte(`{"notebooks":[{"id":"root","name":"Notes","parentId":null},{"id":"other","name":"Other","parentId":null}],"notes":[]}`)); err != nil {
				t.Fatal(err)
			}
			lib := librarytest.New(repo)
			files := &faultyFiles{Store: foldersyncstore.New(profile)}
			s := engine.New(lib.Repository, markdownio.NewScanner(), files, fakeBranchReader{})
			if _, err := s.Enable(other, "other", nil); err != nil {
				t.Fatal(err)
			}
			addNote(t, lib, "a", "root", "First", "1")
			addNote(t, lib, "b", "root", "Second", "2")
			sub, parent := "sub", "root"
			if err := lib.AddNotebook(domain.Notebook{ID: sub, Name: "Sub", ParentID: &parent}); err != nil {
				t.Fatal(err)
			}
			addNote(t, lib, "c", sub, "Third", "3")
			if err := os.WriteFile(filepath.Join(folder, "Imported.md"), []byte("external"), 0600); err != nil {
				t.Fatal(err)
			}
			snapshot := func() string {
				config, err := os.ReadFile(filepath.Join(profile, "folder-sync.json"))
				if err != nil {
					t.Fatal(err)
				}
				data, err := lib.LoadLibrary()
				if err != nil {
					t.Fatal(err)
				}
				out := string(config)
				for _, book := range data.Notebooks {
					out += book.ID
				}
				for _, note := range data.Notes {
					out += note.ID
				}
				_ = filepath.WalkDir(folder, func(path string, _ os.DirEntry, _ error) error {
					out += path
					return nil
				})
				return out
			}
			before := snapshot()
			granted, undone := false, false
			commit := func([]string) (func(), error) {
				if step == "commit" {
					return nil, errors.New("revoked")
				}
				granted = true
				return func() { undone = true }, nil
			}
			switch step {
			case "export":
				files.failWrite = 3
			case "config":
				files.failConfig = true
			case "library":
				repo.fail = true
			}
			req := engine.LinkRequest{Folder: folder, NotebookID: "root"}
			if _, err := s.Link(req, commit); err == nil {
				t.Fatal("linked")
			}
			repo.fail = false
			if after := snapshot(); after != before {
				t.Fatalf("left behind:\n%s\n%s", before, after)
			}
			if granted && !undone {
				t.Fatal("grant not taken back")
			}
			if len(s.Status()) != 1 {
				t.Fatalf("bindings %v", s.Status())
			}
			step = ""
			result, err := s.Link(req, func([]string) (func(), error) { return func() {}, nil })
			if err != nil || result.Imported != 1 || len(s.Status()) != 2 {
				t.Fatalf("retry %+v %v", result, err)
			}
		})
	}
}
