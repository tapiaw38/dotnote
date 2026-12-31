package engine_test

import (
	"os"
	"path/filepath"
	"testing"

	foldersyncstore "dotnote/internal/adapters/datasources/foldersync"
	"dotnote/internal/adapters/datasources/markdownio"
	"dotnote/internal/usecases/foldersync/engine"
	"dotnote/internal/usecases/library/librarytest"
)

func TestLongTitleKeepsAlreadyLinkedFile(t *testing.T) {
	profile, folder := t.TempDir(), t.TempDir()
	repo := librarytest.OpenStore(t, profile)
	if err := repo.Seed([]byte(`{"notebooks":[{"id":"root","name":"Notes","parentId":null}],"notes":[]}`)); err != nil {
		t.Fatal(err)
	}
	lib := librarytest.New(repo)
	open := func() *engine.Service {
		return engine.New(lib.Repository, markdownio.NewScanner(), foldersyncstore.New(profile), fakeBranchReader{})
	}
	legacy := longTitle[:100] + ".md"
	path := filepath.Join(folder, legacy)
	addNote(t, lib, "n", "root", longTitle, "one")
	if err := os.WriteFile(path, []byte("one"), 0600); err != nil {
		t.Fatal(err)
	}
	s := open()
	if _, err := s.Enable(folder, "root", nil); err != nil {
		t.Fatal(err)
	}
	syncTimes(t, s, 3)
	s = open()
	if err := lib.UpdateNoteBody("n", "two"); err != nil {
		t.Fatal(err)
	}
	syncTimes(t, s, 3)
	if names := files(t, folder); len(names) != 1 || names[0] != legacy {
		t.Fatalf("names %q", names)
	}
	if got := content(t, path); got != "two" || noteCount(t, lib) != 1 || s.Status()[0].Conflicts != 0 {
		t.Fatalf("content %q notes %d conflicts %d", got, noteCount(t, lib), s.Status()[0].Conflicts)
	}
	data, _ := lib.LoadLibrary()
	rel, err := s.SyncNote("n", data.Notes[0].UpdatedAt, nil)
	if err != nil || rel != legacy || len(files(t, folder)) != 1 {
		t.Fatalf("explicit sync %q %v", rel, err)
	}
}
