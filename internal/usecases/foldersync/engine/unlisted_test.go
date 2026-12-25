package engine_test

import (
	"dotnote/internal/usecases/library/librarytest"
	"os"
	"path/filepath"
	"testing"

	"dotnote/internal/domain"
	"dotnote/internal/usecases/foldersync/engine"
)

func TestSyncNeverOverwritesFilesTheScannerDoesNotList(t *testing.T) {
	for name, place := range map[string]struct{ notebook, title, path string }{
		"hidden file":   {"", ".env notes", ".env notes.md"},
		"hidden folder": {".private", "Inside", ".private/Inside.md"},
	} {
		for _, action := range []string{"enable", "periodic", "link"} {
			t.Run(name+" "+action, func(t *testing.T) {
				s, lib, folder, root := setup(t)
				folder, _ = filepath.EvalSymlinks(folder)
				book := root
				if place.notebook != "" {
					book = "hidden"
					if err := lib.AddNotebook(domain.Notebook{ID: book, Name: place.notebook, ParentID: &root}); err != nil {
						t.Fatal(err)
					}
				}
				path := filepath.Join(folder, place.path)
				external := func() {
					if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(path, []byte("external work"), 0600); err != nil {
						t.Fatal(err)
					}
				}
				var err error
				switch action {
				case "enable":
					external()
					addNote(t, lib, "n", book, place.title, "from dotnote")
					_, err = s.Enable(folder, root, nil)
				case "periodic":
					if _, err = s.Enable(folder, root, nil); err != nil {
						t.Fatal(err)
					}
					addNote(t, lib, "n", book, place.title, "from dotnote")
					external()
				case "link":
					external()
					addNote(t, lib, "n", book, place.title, "from dotnote")
					_, err = s.Link(engine.LinkRequest{Folder: folder, NotebookID: root}, func([]string) (func(), error) { return func() {}, nil })
				}
				if err != nil {
					t.Fatal(err)
				}
				syncTimes(t, s, 3)
				if got := content(t, path); got != "external work" {
					t.Fatalf("overwritten: %q", got)
				}
				if s.Status()[0].Conflicts != 1 {
					t.Fatalf("conflicts=%d", s.Status()[0].Conflicts)
				}
				if noteCount(t, lib) != 1 {
					t.Fatal("imported the unlisted file")
				}
			})
		}
	}
}

func TestSyncFollowsItsOwnHiddenFiles(t *testing.T) {
	s, lib, folder, root := setup(t)
	if _, err := s.Enable(folder, root, nil); err != nil {
		t.Fatal(err)
	}
	addNote(t, lib, "n", root, ".draft", "one")
	path := filepath.Join(folder, ".draft.md")
	syncTimes(t, s, 2)
	if content(t, path) != "one" {
		t.Fatal("not written")
	}
	if err := lib.UpdateNoteBody("n", "two"); err != nil {
		t.Fatal(err)
	}
	syncTimes(t, s, 2)
	if content(t, path) != "two" {
		t.Fatal("local edit not written")
	}
	if err := os.WriteFile(path, []byte("three"), 0600); err != nil {
		t.Fatal(err)
	}
	syncTimes(t, s, 2)
	data, err := lib.LoadLibrary()
	if err != nil {
		t.Fatal(err)
	}
	if len(data.Notes) != 1 || data.Notes[0].Body != "three" || content(t, path) != "three" {
		t.Fatalf("external edit: %d notes, %q", len(data.Notes), data.Notes[0].Body)
	}
}

func syncTimes(t *testing.T, s *engine.Service, n int) {
	t.Helper()
	for range n {
		if err := s.SyncNow(); err != nil {
			t.Fatal(err)
		}
	}
}

func noteCount(t *testing.T, lib *librarytest.Service) int {
	t.Helper()
	data, err := lib.LoadLibrary()
	if err != nil {
		t.Fatal(err)
	}
	return len(data.Notes)
}
