package engine_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	foldersyncstore "dotnote/internal/adapters/datasources/foldersync"
	"dotnote/internal/adapters/datasources/markdownio"
	"dotnote/internal/usecases/foldersync/engine"
	"dotnote/internal/usecases/library/librarytest"
)

func TestPollingImportsExternalFilesLikeElectron(t *testing.T) {
	profile := t.TempDir()
	folder := t.TempDir()
	root := "root"
	repo := librarytest.OpenStore(t, profile)
	if err := repo.Seed([]byte(`{"notebooks":[{"id":"root","name":"Root","parentId":null}],"notes":[]}`)); err != nil {
		t.Fatal(err)
	}
	lib := librarytest.New(repo)
	syncer := engine.New(lib.Repository, markdownio.NewScanner(), foldersyncstore.New(profile), fakeBranchReader{})
	if _, err := syncer.Enable(folder, root, []string{}); err != nil {
		t.Fatal(err)
	}
	syncer.StartPolling(10 * time.Millisecond)
	defer syncer.StopPolling()
	if err := os.WriteFile(filepath.Join(folder, "c.md"), []byte("added"), 0600); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		loaded, err := lib.LoadLibrary()
		if err != nil {
			t.Fatal(err)
		}
		if len(loaded.Notes) == 1 && loaded.Notes[0].Title == "c" {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("periodic sync did not import new file")
}
