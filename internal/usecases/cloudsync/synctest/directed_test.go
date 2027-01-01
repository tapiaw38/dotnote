package synctest

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"dotnote/internal/adapters/integrations/synccloud"
	"dotnote/internal/domain"
	"dotnote/internal/platform/synccrypto"
	"dotnote/internal/usecases/cloudsync"
	"dotnote/internal/usecases/cloudsync/engine"
)

func TestNotebookDeletedDuringRemoteInsertion(t *testing.T) {
	_, peers := group(t, 2)
	update(t, peers[0], func(l *domain.Library) { l.Notebooks = append(l.Notebooks, domain.Notebook{ID: "book", Name: "Book"}) })
	settle(t, peers)
	update(t, peers[0], func(l *domain.Library) {
		l.Notebooks = slices.DeleteFunc(l.Notebooks, func(b domain.Notebook) bool { return b.ID == "book" })
	})
	update(t, peers[1], func(l *domain.Library) {
		id := "book"
		l.Notes = append(l.Notes, domain.Note{ID: "note", Title: "new", Body: "preserve", NotebookID: &id, Tags: []string{}, Status: domain.NoteStatusActive})
	})
	settle(t, peers)
	assertConverged(t, peers)
	for _, p := range peers {
		n := snapshot(t, p).NoteByID("note")
		if n == nil || n.Body != "preserve" || n.NotebookID != nil {
			t.Fatalf("orphan note %+v", n)
		}
	}
}

func TestConcurrentNotebookMovesAvoidCycle(t *testing.T) {
	_, peers := group(t, 2)
	update(t, peers[0], func(l *domain.Library) { l.Notebooks = []domain.Notebook{{ID: "a", Name: "A"}, {ID: "b", Name: "B"}} })
	settle(t, peers)
	update(t, peers[0], func(l *domain.Library) { id := "b"; l.NotebookByID("a").ParentID = &id })
	update(t, peers[1], func(l *domain.Library) { id := "a"; l.NotebookByID("b").ParentID = &id })
	settle(t, peers)
	assertConverged(t, peers)
	for _, p := range peers {
		l := snapshot(t, p)
		a, b := l.NotebookByID("a"), l.NotebookByID("b")
		if a == nil || b == nil || (a.ParentID != nil && b.ParentID != nil) {
			t.Fatalf("cycle: %+v %+v", a, b)
		}
	}
}

func TestRemoteLibraryDeletedAndDifferentAccount(t *testing.T) {
	server, peers := group(t, 2)
	update(t, peers[0], func(l *domain.Library) {
		l.Notes = append(l.Notes, domain.Note{ID: "note", Title: "local", Body: "keep", Tags: []string{}, Status: domain.NoteStatusActive})
	})
	before := snapshot(t, peers[0])
	peers[0].session.id = "other"
	if err := peers[0].engine.Sync(ctx); err == nil {
		t.Fatal("different account accepted")
	}
	if !reflect.DeepEqual(before, snapshot(t, peers[0])) {
		t.Fatal("account mismatch changed library")
	}
	peers[0].session.id = "user"
	if err := server.Client().DeleteLibrary(ctx, libraryID); err != nil {
		t.Fatal(err)
	}
	if err := peers[0].engine.Sync(ctx); err == nil {
		t.Fatal("missing cloud library accepted")
	}
	if !reflect.DeepEqual(before, snapshot(t, peers[0])) {
		t.Fatal("remote deletion changed library")
	}
}

func TestCommitResponseLostWhileOtherPeerEdits(t *testing.T) {
	server, peers := group(t, 2)
	update(t, peers[0], func(l *domain.Library) {
		l.Notes = append(l.Notes, domain.Note{ID: "n", Title: "note", Body: "base\n", Tags: []string{}, Status: domain.NoteStatusActive})
	})
	settle(t, peers)
	update(t, peers[0], func(l *domain.Library) { l.NoteByID("n").Body += "alice\n" })
	var injected bool
	server.SetHook(func(_ context.Context, op, phase string) error {
		if op == "Commit" && phase == "after" && !injected {
			injected = true
			return errors.New("lost response")
		}
		return nil
	})
	if err := peers[0].engine.Sync(ctx); err == nil || !injected {
		t.Fatalf("expected lost response: %v", err)
	}
	server.SetHook(nil)
	update(t, peers[1], func(l *domain.Library) { l.NoteByID("n").Body += "bob\n" })
	if err := peers[1].engine.Sync(ctx); err != nil {
		t.Fatal(err)
	}
	peers[0].restart()
	settle(t, peers)
	assertConverged(t, peers)
	var all strings.Builder
	for _, p := range peers {
		for _, n := range snapshot(t, p).Notes {
			all.WriteString(n.Body)
			for _, rev := range n.Revisions {
				all.WriteString(rev.Body)
			}
		}
	}
	if !strings.Contains(all.String(), "alice") || !strings.Contains(all.String(), "bob") {
		t.Fatal("lost text")
	}
}

func TestQuotaPauseThenRetry(t *testing.T) {
	server, peers := group(t, 2)
	update(t, peers[0], func(l *domain.Library) {
		l.Notes = append(l.Notes, domain.Note{ID: "n", Title: "note", Body: "text", Tags: []string{}, Status: domain.NoteStatusActive})
	})
	server.SetHook(func(_ context.Context, op, phase string) error {
		if op == "Upload" && phase == "before" {
			return synccloud.ErrQuota
		}
		return nil
	})
	if err := peers[0].engine.Sync(ctx); err == nil {
		t.Fatal("quota failure was ignored")
	}
	server.SetHook(nil)
	settle(t, peers)
	assertConverged(t, peers)
	if snapshot(t, peers[1]).NoteByID("n") == nil {
		t.Fatal("note lost after quota")
	}
}

func TestOldKeyDoesNotResumeDifferentCloudLibrary(t *testing.T) {
	_, peers := group(t, 2)
	old, err := synccrypto.GenerateLibraryKey()
	if err != nil {
		t.Fatal(err)
	}
	if err := peers[1].repo.DisableSync(ctx); err != nil {
		t.Fatal(err)
	}
	if err := peers[1].secrets.SaveLibraryKey(old); err != nil {
		t.Fatal(err)
	}
	service := cloudsync.NewService(peers[1].repo, peers[1].client, peers[1].secrets, peers[1].session, engine.RealClock{}, nil, nil, nil)
	defer service.Close()
	result, appErr := cloudsync.NewStartSyncSetupUsecase(service).Execute(ctx, cloudsync.StartSyncSetupInput{})
	if appErr == nil && result.Data.Mode == "resume" {
		t.Fatal("stale key offered as valid resume")
	}
}
