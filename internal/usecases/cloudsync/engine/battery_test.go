package engine_test

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"dotnote/internal/adapters/integrations/synccloud/memory"
	"dotnote/internal/domain"
	"dotnote/internal/usecases/cloudsync/engine"
)

func profiles(t *testing.T, n int) (*memory.Server, []*profile) {
	t.Helper()
	server := memory.NewServer(0)
	client := engine.AdaptClient(server.Client())
	out := make([]*profile, n)
	for i := range out {
		out[i] = openProfile(t, client)
	}
	activate(t, out, server)
	return server, out
}

func TestTwoAndThreeProfilesConverge(t *testing.T) {
	for _, n := range []int{2, 3} {
		_, items := profiles(t, n)
		addNote(t, items[0].repo, "shared", "Shared", "hello", nil)
		syncAll(t, items...)
		sameLibraries(t, items...)
		for _, item := range items {
			if pendingCount(t, item.repo) != 0 {
				t.Fatal("pending")
			}
		}
	}
}

func TestMergeRows(t *testing.T) {
	_, items := profiles(t, 2)
	addNote(t, items[0].repo, "n", "Title", "one\nkeep\ntwo\n", nil)
	syncAll(t, items...)
	editNote(t, items[0].repo, "n", "one\nkeep\nlocal\n")
	editNote(t, items[1].repo, "n", "remote\nkeep\ntwo\n")
	syncAll(t, items...)
	sameLibraries(t, items...)
	note := libraryOf(t, items[0].repo).NoteByID("n")
	if note == nil || !strings.Contains(note.Body, "local") || !strings.Contains(note.Body, "remote") {
		t.Fatalf("line merge: %+v", note)
	}
	editNote(t, items[0].repo, "n", "same-line-a")
	editNote(t, items[1].repo, "n", "same-line-b")
	items[0].sync(t)
	items[1].sync(t)
	items[0].sync(t)
	copies := 0
	for _, note := range libraryOf(t, items[1].repo).Notes {
		if note.ConflictCopy {
			copies++
		}
	}
	if copies == 0 {
		t.Fatal("expected conflict copy")
	}
}

func TestLostCommitDoesNotDuplicate(t *testing.T) {
	server, items := profiles(t, 2)
	addNote(t, items[0].repo, "n", "Title", "body", nil)
	var once bool
	server.SetHook(func(_ context.Context, operation, phase string) error {
		if operation == "Commit" && phase == "after" && !once {
			once = true
			return errors.New("lost")
		}
		return nil
	})
	if err := items[0].engine.Sync(context.Background()); err == nil {
		t.Fatal("expected lost commit")
	}
	server.SetHook(nil)
	items[0].restart()
	editNote(t, items[0].repo, "n", "body continued")
	syncAll(t, items...)
	sameLibraries(t, items...)
	for _, note := range libraryOf(t, items[1].repo).Notes {
		if note.ConflictCopy {
			t.Fatal("conflict copy")
		}
	}
	if libraryOf(t, items[1].repo).NoteByID("n").Body != "body continued" {
		t.Fatal(libraryOf(t, items[1].repo).NoteByID("n").Body)
	}
}

func TestEditDuringUploadStaysPending(t *testing.T) {
	server, items := profiles(t, 2)
	addNote(t, items[0].repo, "n", "Title", "before", nil)
	var once bool
	server.SetHook(func(_ context.Context, operation, phase string) error {
		if operation == "Upload" && phase == "before" && !once {
			once = true
			editNote(t, items[0].repo, "n", "during")
		}
		return nil
	})
	items[0].sync(t)
	server.SetHook(nil)
	if pendingCount(t, items[0].repo) == 0 {
		t.Fatal("edit during upload was cleared")
	}
	syncAll(t, items...)
	if libraryOf(t, items[1].repo).NoteByID("n").Body != "during" {
		t.Fatal("edit did not arrive")
	}
}

func TestTamperedObjectLeavesLibrary(t *testing.T) {
	server, items := profiles(t, 2)
	addNote(t, items[0].repo, "n", "Secret title", "secret body", nil)
	items[0].sync(t)
	before := libraryOf(t, items[1].repo)
	bad := &tamperClient{Client: engine.AdaptClient(server.Client())}
	items[1].client = bad
	items[1].restart()
	if err := items[1].engine.Sync(context.Background()); err == nil {
		t.Fatal("expected reject")
	}
	after := libraryOf(t, items[1].repo)
	if len(after.Notes) != len(before.Notes) {
		t.Fatal("library changed")
	}
}

type tamperClient struct{ engine.Client }

func (c *tamperClient) Download(ctx context.Context, libraryID string, ids []string) ([]engine.Object, error) {
	objects, err := c.Client.Download(ctx, libraryID, ids)
	if err != nil || len(objects) == 0 {
		return objects, err
	}
	objects[0].Data = append([]byte{}, objects[0].Data...)
	objects[0].Data[len(objects[0].Data)-1] ^= 0xff
	return objects, nil
}

func TestSyncOffMakesNoCalls(t *testing.T) {
	server := memory.NewServer(0)
	calls := 0
	server.SetHook(func(context.Context, string, string) error {
		calls++
		return nil
	})
	item := openProfile(t, engine.AdaptClient(server.Client()))
	if err := item.engine.Sync(context.Background()); err != nil {
		t.Fatal(err)
	}
	if calls != 0 {
		t.Fatalf("calls %d", calls)
	}
}

func TestUploadedBytesHideContent(t *testing.T) {
	server := memory.NewServer(0)
	client := engine.AdaptClient(server.Client())
	item := openProfile(t, client)
	activate(t, []*profile{item}, server)
	addNote(t, item.repo, "real-note-id", "Visible title", "Visible body", nil)
	item.sync(t)
	page, err := client.Changes(context.Background(), "11111111-1111-4111-8111-111111111111", 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, change := range page.Changes {
		if strings.Contains(change.EntityID, "real-note-id") || change.EntityID == "real-note-id" {
			t.Fatal("real id leaked")
		}
		if change.Deleted {
			continue
		}
		objects, err := client.Download(context.Background(), "11111111-1111-4111-8111-111111111111", []string{change.ObjectID})
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Contains(objects[0].Data, []byte("Visible title")) || bytes.Contains(objects[0].Data, []byte("Visible body")) || bytes.Contains(objects[0].Data, []byte("real-note-id")) {
			t.Fatal("plaintext leaked")
		}
	}
}

func TestNotebookArrivesBeforeNote(t *testing.T) {
	server, items := profiles(t, 2)
	err := items[0].repo.UpdateLibrary(context.Background(), func(lib *domain.Library) (bool, error) {
		for i := 0; i < 120; i++ {
			lib.Notebooks = append(lib.Notebooks, domain.Notebook{ID: "book-" + itoa(i), Name: "Book"})
		}
		parent := "book-119"
		lib.Notes = append(lib.Notes, domain.Note{ID: "late", NotebookID: &parent, Title: "Late", Body: "note", Tags: []string{}, Status: domain.NoteStatusActive})
		return true, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	server.SetHook(func(_ context.Context, operation, phase string) error {
		if operation == "Commit" && phase == "after" {
			_ = items[1].engine.Sync(context.Background())
			lib := libraryOf(t, items[1].repo)
			if lib.NoteByID("late") != nil && lib.NotebookByID("book-119") == nil {
				t.Fatal("note arrived without notebook")
			}
		}
		return nil
	})
	items[0].sync(t)
	server.SetHook(nil)
	syncAll(t, items...)
	if libraryOf(t, items[1].repo).NoteByID("late") == nil || libraryOf(t, items[1].repo).NotebookByID("book-119") == nil {
		t.Fatal("missing note or notebook")
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [12]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}

func TestFirstUploadFiveThousand(t *testing.T) {
	_, items := profiles(t, 2)
	err := items[0].repo.UpdateLibrary(context.Background(), func(lib *domain.Library) (bool, error) {
		for i := 0; i < 5000; i++ {
			lib.Notes = append(lib.Notes, domain.Note{ID: "bulk-" + itoa(i), Title: "Bulk", Body: "body", Tags: []string{}, Status: domain.NoteStatusActive})
		}
		return true, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	syncAll(t, items...)
	if libraryOf(t, items[1].repo).NoteByID("bulk-4999") == nil {
		t.Fatal("missing bulk note")
	}
	sameLibraries(t, items...)
}
