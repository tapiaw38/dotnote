package engine_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	foldersyncstore "dotnote/internal/adapters/datasources/foldersync"
	"dotnote/internal/adapters/datasources/markdownio"
	"dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/adapters/integrations/synccloud/memory"
	"dotnote/internal/domain"
	"dotnote/internal/usecases/cloudsync/engine"
	folderengine "dotnote/internal/usecases/foldersync/engine"
)

type countingStore struct {
	library.Repository
	gets atomic.Int32
}

func (s *countingStore) GetLibrary(ctx context.Context) (*domain.Library, error) {
	s.gets.Add(1)
	return s.Repository.GetLibrary(ctx)
}

type downloadCounter struct {
	engine.Client
	downloads atomic.Int32
}

func (c *downloadCounter) Download(ctx context.Context, libraryID string, ids []string) ([]engine.Object, error) {
	c.downloads.Add(1)
	return c.Client.Download(ctx, libraryID, ids)
}

type blockLibrary struct {
	engine.Client
	started chan struct{}
	release chan struct{}
}

func (c *blockLibrary) GetLibrary(ctx context.Context) (*engine.RemoteLibrary, error) {
	select {
	case <-c.started:
	default:
		close(c.started)
	}
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-c.release:
		return c.Client.GetLibrary(ctx)
	}
}

type noBranch struct{}

func (noBranch) ReadBranch(string) string { return "" }

func TestIdleCycleDoesNotReadLibrary(t *testing.T) {
	_, items := profiles(t, 1)
	store := &countingStore{Repository: items[0].repo}
	items[0].engine = engine.New(store, items[0].client, items[0].secrets, fixedSession{id: "user"}, engine.RealClock{}, items[0].files, nil, nil)
	items[0].sync(t)
	store.gets.Store(0)
	items[0].sync(t)
	if store.gets.Load() != 0 {
		t.Fatalf("GetLibrary calls %d", store.gets.Load())
	}
}

func TestOwnRevisionIsNotDownloadedAgain(t *testing.T) {
	server, items := profiles(t, 1)
	addNote(t, items[0].repo, "n", "Title", "body", nil)
	items[0].sync(t)
	counter := &downloadCounter{Client: engine.AdaptClient(server.Client())}
	items[0].client = counter
	items[0].restart()
	items[0].sync(t)
	if counter.downloads.Load() != 0 {
		t.Fatalf("downloads %d", counter.downloads.Load())
	}
}

func TestDeletedConflictWithoutBaseKeepsLocalNote(t *testing.T) {
	_, items := profiles(t, 2)
	addNote(t, items[0].repo, "old", "Old", "remote", nil)
	items[0].sync(t)
	if err := items[0].repo.UpdateLibrary(context.Background(), func(lib *domain.Library) (bool, error) {
		kept := lib.Notes[:0]
		for _, note := range lib.Notes {
			if note.ID != "old" {
				kept = append(kept, note)
			}
		}
		lib.Notes = kept
		return true, nil
	}); err != nil {
		t.Fatal(err)
	}
	items[0].sync(t)
	items[1].sync(t)
	addNote(t, items[1].repo, "old", "Imported", "local", nil)
	syncAll(t, items...)
	note := libraryOf(t, items[0].repo).NoteByID("old")
	if note == nil || note.Body != "local" {
		t.Fatalf("imported note lost: %+v", note)
	}
	if pendingCount(t, items[1].repo) != 0 {
		t.Fatal("pending")
	}
}

func TestDisableCancelsCycleBeforeWrite(t *testing.T) {
	server, items := profiles(t, 1)
	addNote(t, items[0].repo, "n", "Title", "body", nil)
	blocker := &blockLibrary{Client: engine.AdaptClient(server.Client()), started: make(chan struct{}), release: make(chan struct{})}
	items[0].engine = engine.New(items[0].repo, blocker, items[0].secrets, fixedSession{id: "user"}, engine.RealClock{}, items[0].files, nil, nil)
	done := make(chan error, 1)
	go func() { done <- items[0].engine.Sync(context.Background()) }()
	<-blocker.started
	if err := items[0].engine.Hold(func() error {
		return items[0].repo.DisableSync(context.Background())
	}); err != nil {
		t.Fatal(err)
	}
	close(blocker.release)
	if err := <-done; err == nil {
		t.Fatal("expected canceled cycle")
	}
	state, err := items[0].repo.SyncState(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if state.Enabled || state.Cursor != 0 {
		t.Fatalf("sync wrote after disable: %+v", state)
	}
	bases, err := items[0].repo.ListSyncBases(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(bases) != 0 {
		t.Fatal("base written after disable")
	}
}

func TestLastSyncedSurvivesRestart(t *testing.T) {
	_, items := profiles(t, 1)
	items[0].sync(t)
	items[0].restart()
	status, err := items[0].engine.Status(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if status.LastSyncedAt == nil {
		t.Fatal("last sync lost")
	}
}

func TestBusyErrorIsTemporary(t *testing.T) {
	server, items := profiles(t, 1)
	server.SetHook(func(context.Context, string, string) error {
		return errors.New("database is locked")
	})
	err := items[0].engine.Sync(context.Background())
	if err == nil {
		t.Fatal("expected error")
	}
	status, statusErr := items[0].engine.Status(context.Background())
	if statusErr != nil {
		t.Fatal(statusErr)
	}
	if status.Phase != "retrying" {
		t.Fatalf("phase %s", status.Phase)
	}
}

func TestFolderNotebookDoesNotLoop(t *testing.T) {
	_, items := profiles(t, 2)
	syncers := make([]*folderengine.Service, len(items))
	for i, item := range items {
		profile := t.TempDir()
		folder := filepath.Join(t.TempDir(), "notes")
		if err := os.Mkdir(folder, 0o700); err != nil {
			t.Fatal(err)
		}
		book := "linked-" + itoa(i)
		if err := item.repo.UpdateLibrary(context.Background(), func(lib *domain.Library) (bool, error) {
			lib.Notebooks = append(lib.Notebooks, domain.Notebook{ID: book, Name: "Linked"})
			return true, nil
		}); err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			if err := os.WriteFile(filepath.Join(folder, "Plan.md"), []byte("from folder"), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		syncers[i] = folderengine.New(item.repo, markdownio.NewScanner(), foldersyncstore.New(profile), noBranch{})
		if _, err := syncers[i].Enable(folder, book, nil); err != nil {
			t.Fatal(err)
		}
	}
	for round := 0; round < 4; round++ {
		for i, item := range items {
			if err := syncers[i].SyncNow(); err != nil {
				t.Fatal(err)
			}
			item.sync(t)
		}
	}
	for i, item := range items {
		if err := syncers[i].SyncNow(); err != nil {
			t.Fatal(err)
		}
		item.sync(t)
		if pendingCount(t, item.repo) != 0 {
			t.Fatal("folder sync kept cloud sync pending")
		}
	}
	sameLibraries(t, items...)
	found := false
	for _, note := range libraryOf(t, items[1].repo).Notes {
		if note.Body == "from folder" {
			found = true
		}
	}
	if !found {
		t.Fatal("folder note did not sync")
	}
}

type fakeClock struct {
	mu     chan struct{}
	now    time.Time
	timers []fakeTimer
}

type fakeTimer struct {
	at time.Time
	ch chan time.Time
}

func newFakeClock() *fakeClock {
	return &fakeClock{mu: make(chan struct{}, 1), now: time.Unix(0, 0)}
}

func (c *fakeClock) lock()   { c.mu <- struct{}{} }
func (c *fakeClock) unlock() { <-c.mu }

func (c *fakeClock) Now() time.Time {
	c.lock()
	defer c.unlock()
	return c.now
}

func (c *fakeClock) Sleep(ctx context.Context, delay time.Duration) error {
	timer := c.After(delay)
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer:
		return nil
	}
}

func (c *fakeClock) After(delay time.Duration) <-chan time.Time {
	c.lock()
	defer c.unlock()
	ch := make(chan time.Time, 1)
	c.timers = append(c.timers, fakeTimer{at: c.now.Add(delay), ch: ch})
	return ch
}

func (c *fakeClock) Advance(delay time.Duration) {
	c.lock()
	defer c.unlock()
	c.now = c.now.Add(delay)
	kept := c.timers[:0]
	for _, timer := range c.timers {
		if !timer.at.After(c.now) {
			timer.ch <- c.now
			continue
		}
		kept = append(kept, timer)
	}
	c.timers = kept
}

func TestRunnerBackoffCloseAndSyncNow(t *testing.T) {
	server := memory.NewServer(0)
	client := engine.AdaptClient(server.Client())
	item := openProfile(t, client)
	activate(t, []*profile{item}, server)
	clock := newFakeClock()
	runner := engine.NewRunner(item.engine, clock)
	var calls atomic.Int32
	server.SetHook(func(context.Context, string, string) error {
		calls.Add(1)
		return errors.New("offline")
	})
	runner.Start()
	deadline := time.Now().Add(2 * time.Second)
	for calls.Load() == 0 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if calls.Load() == 0 {
		t.Fatal("runner did not sync")
	}
	before := calls.Load()
	done := make(chan struct{})
	go func() {
		runner.SyncNow(context.Background())
		runner.NotifySession()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("sync now blocked")
	}
	closed := make(chan struct{})
	go func() {
		runner.Close()
		close(closed)
	}()
	select {
	case <-closed:
	case <-time.After(2 * time.Second):
		t.Fatal("close waited on the clock")
	}
	if calls.Load() < before {
		t.Fatal("calls")
	}
}
