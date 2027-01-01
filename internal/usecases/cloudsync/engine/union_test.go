package engine_test

import (
	"context"
	"testing"

	"dotnote/internal/domain"
	"dotnote/internal/usecases/cloudsync/engine"
)

func TestFirstUnionDropsUntouchedStarters(t *testing.T) {
	_, items := profiles(t, 2)
	remote := libraryOf(t, items[0].repo)
	local := libraryOf(t, items[1].repo)
	if len(remote.Notes) == 0 || len(local.Notes) == 0 {
		t.Fatal("empty")
	}
	for _, note := range local.Notes {
		if remote.NoteByID(note.ID) == nil && note.Title == "Welcome to Dotnote" {
			t.Fatal("untouched starter stayed")
		}
	}
	sameLibraries(t, items...)
}

func TestEditedStarterNotebookStays(t *testing.T) {
	server, items := profiles(t, 1)
	_ = server
	lib := libraryOf(t, items[0].repo)
	bookID := lib.Notebooks[0].ID
	err := items[0].repo.UpdateLibrary(context.Background(), func(lib *domain.Library) (bool, error) {
		book := lib.NotebookByID(bookID)
		book.Name = "Mine"
		return true, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	items[0].sync(t)
	other := openProfile(t, items[0].client)
	key, _ := items[0].secrets.LoadLibraryKey()
	code, _ := items[0].secrets.LoadRecoveryCode()
	_ = other.secrets.SaveLibraryKey(key)
	_ = other.secrets.SaveRecoveryCode(code)
	state, _ := items[0].repo.SyncState(context.Background())
	if err := other.repo.EnableSync(context.Background(), "user", state.LibraryID); err != nil {
		t.Fatal(err)
	}
	edited := libraryOf(t, other.repo)
	editedID := edited.Notebooks[0].ID
	if err := other.repo.UpdateLibrary(context.Background(), func(lib *domain.Library) (bool, error) {
		lib.NotebookByID(editedID).Name = "Local book"
		return true, nil
	}); err != nil {
		t.Fatal(err)
	}
	other.sync(t)
	if libraryOf(t, other.repo).NotebookByID(editedID) == nil {
		t.Fatal("edited starter notebook removed")
	}
}

func TestAccountChangePauses(t *testing.T) {
	_, items := profiles(t, 1)
	before := libraryOf(t, items[0].repo)
	items[0].engine = engine.New(items[0].repo, items[0].client, items[0].secrets, fixedSession{id: "other"}, engine.RealClock{}, items[0].files, nil, nil)
	if err := items[0].engine.Sync(context.Background()); err == nil {
		t.Fatal("expected pause")
	}
	status, err := items[0].engine.Status(context.Background())
	if err != nil || status.Reason != "account_changed" {
		t.Fatalf("%+v %v", status, err)
	}
	after := libraryOf(t, items[0].repo)
	if len(after.Notes) != len(before.Notes) {
		t.Fatal("library changed")
	}
}
