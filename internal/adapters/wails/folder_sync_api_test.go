package wailsadapter

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFolderSyncAPIImportsFilesAddedAfterEnable(t *testing.T) {
	profile := t.TempDir()
	folder := t.TempDir()
	ctx := testContext(t, profile)
	lib, err := testLibrary(ctx).LoadLibrary()
	if err != nil {
		t.Fatal(err)
	}
	root := lib.Notebooks[0].ID
	api := NewFolderSyncAPI(ctx.Usecases.FolderSync)
	if _, err = api.Enable(EnableRequest{Folder: folder, NotebookID: root, Only: []string{}}); err != nil {
		t.Fatal(err)
	}
	added := filepath.Join(folder, "c.md")
	if err = os.WriteFile(added, []byte("new external note"), 0600); err != nil {
		t.Fatal(err)
	}
	if err = api.SyncNow(); err != nil {
		t.Fatal(err)
	}
	lib, err = testLibrary(ctx).LoadLibrary()
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, note := range lib.Notes {
		if note.Title == "c" && note.Body == "new external note" {
			found = true
		}
	}
	if !found {
		t.Fatalf("new file absent from library: %+v", lib.Notes)
	}
}
