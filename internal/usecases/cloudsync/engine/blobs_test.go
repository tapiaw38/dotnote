package engine_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"dotnote/internal/adapters/integrations/synccloud/memory"
	"dotnote/internal/domain"
	"dotnote/internal/platform/synccrypto"
	"dotnote/internal/usecases/cloudsync/engine"
)

var pngBlob = []byte{137, 80, 78, 71, 13, 10, 26, 10, 0, 0, 0, 13, 73, 72, 68, 82, 0, 0, 0, 1, 0, 0, 0, 1, 8, 6, 0, 0, 0, 31, 21, 196, 137}

type stepClock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *stepClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}
func (c *stepClock) Sleep(context.Context, time.Duration) error { return nil }
func (c *stepClock) After(time.Duration) <-chan time.Time       { return make(chan time.Time) }
func (c *stepClock) advance(d time.Duration) {
	c.mu.Lock()
	c.now = c.now.Add(d)
	c.mu.Unlock()
}

type recordClient struct {
	engine.Client
	mu      sync.Mutex
	uploads [][]byte
	commits []string
}

func (c *recordClient) Upload(ctx context.Context, libraryID string, objects []engine.Object) error {
	c.mu.Lock()
	for _, object := range objects {
		c.uploads = append(c.uploads, append([]byte(nil), object.Data...))
	}
	c.mu.Unlock()
	return c.Client.Upload(ctx, libraryID, objects)
}

func (c *recordClient) Commit(ctx context.Context, libraryID string, changes []engine.Change) ([]engine.Result, error) {
	c.mu.Lock()
	for _, change := range changes {
		c.commits = append(c.commits, change.EntityID)
	}
	c.mu.Unlock()
	return c.Client.Commit(ctx, libraryID, changes)
}

type flipDownload struct {
	engine.Client
	mu    sync.Mutex
	calls int
}

func (c *flipDownload) Download(ctx context.Context, libraryID string, ids []string) ([]engine.Object, error) {
	objects, err := c.Client.Download(ctx, libraryID, ids)
	c.mu.Lock()
	c.calls++
	calls := c.calls
	c.mu.Unlock()
	if err != nil || len(objects) == 0 || calls < 2 {
		return objects, err
	}
	objects[0].Data = append([]byte(nil), objects[0].Data...)
	objects[0].Data[len(objects[0].Data)-1] ^= 1
	return objects, nil
}

type quotaUpload struct {
	engine.Client
}

func (c quotaUpload) Upload(ctx context.Context, libraryID string, objects []engine.Object) error {
	for _, object := range objects {
		if len(object.Data) > 2048 {
			return engine.ErrQuota
		}
	}
	return c.Client.Upload(ctx, libraryID, objects)
}

type failSecondDownload struct {
	engine.Client
	mu    sync.Mutex
	calls int
}

func (c *failSecondDownload) Download(ctx context.Context, libraryID string, ids []string) ([]engine.Object, error) {
	c.mu.Lock()
	c.calls++
	calls := c.calls
	c.mu.Unlock()
	if calls > 1 {
		return nil, errors.New("blob download")
	}
	return c.Client.Download(ctx, libraryID, ids)
}

func putBlob(t *testing.T, item *profile, data []byte) string {
	t.Helper()
	id, _, err := item.files.Add("shot.png", data)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func cite(id string) string { return "![shot](dotnote-asset:" + id + ")" }

func blobPresent(t *testing.T, item *profile, id string) bool {
	t.Helper()
	_, err := item.files.Read(id)
	return err == nil
}

func TestAttachmentSyncsOnceAcrossCitations(t *testing.T) {
	for _, n := range []int{2, 3} {
		server, items := profiles(t, n)
		id := putBlob(t, items[0], pngBlob)
		addNote(t, items[0].repo, "one", "One", cite(id), nil)
		addNote(t, items[0].repo, "two", "Two", cite(id)+" again", nil)
		recorder := &recordClient{Client: items[0].client}
		items[0].client = recorder
		items[0].restart()
		syncAll(t, items...)
		for _, item := range items[1:] {
			if !blobPresent(t, item, id) || libraryOf(t, item.repo).NoteByID("two") == nil {
				t.Fatal("attachment missing")
			}
		}
		uploads := 0
		for _, entity := range recorder.commits {
			key, _ := items[0].secrets.LoadLibraryKey()
			if key.IsBlobEntity(entity) {
				uploads++
			}
			if strings.Contains(entity, id[:16]) {
				t.Fatal("clear id leaked")
			}
		}
		if uploads != 1 {
			t.Fatalf("blob commits %d", uploads)
		}
		for _, sealed := range recorder.uploads {
			if bytes.Contains(sealed, []byte(id)) || bytes.Contains(sealed, []byte(id[:64])) {
				t.Fatal("attachment id in upload")
			}
		}
		_ = server
	}
}

func TestConcurrentBlobUploadAdoptsOneObject(t *testing.T) {
	_, items := profiles(t, 2)
	id := putBlob(t, items[0], pngBlob)
	if err := items[1].files.Put(id, pngBlob); err != nil {
		t.Fatal(err)
	}
	addNote(t, items[0].repo, "a", "A", cite(id), nil)
	addNote(t, items[1].repo, "b", "B", cite(id), nil)
	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); _ = items[0].engine.Sync(context.Background()) }()
	go func() { defer wg.Done(); _ = items[1].engine.Sync(context.Background()) }()
	wg.Wait()
	syncAll(t, items...)
	if !blobPresent(t, items[0], id) || !blobPresent(t, items[1], id) {
		t.Fatal("blob lost")
	}
	sameLibraries(t, items...)
}

func TestBlobCutConverges(t *testing.T) {
	for _, step := range []string{"Changes", "Download", "Upload", "Commit"} {
		for _, phase := range []string{"before", "after"} {
			server := memory.NewServer(0)
			client := itemsClient(server)
			items := []*profile{openProfile(t, client), openProfile(t, client)}
			activate(t, items, server)
			id := putBlob(t, items[0], pngBlob)
			addNote(t, items[0].repo, "cut", "Cut", cite(id), nil)
			var fired bool
			server.SetHook(func(_ context.Context, operation, when string) error {
				if operation == step && when == phase && !fired {
					fired = true
					return errors.New("cut")
				}
				return nil
			})
			_ = items[0].engine.Sync(context.Background())
			server.SetHook(nil)
			items[0].restart()
			syncAll(t, items...)
			if !blobPresent(t, items[1], id) || libraryOf(t, items[1].repo).NoteByID("cut") == nil {
				t.Fatalf("%s %s lost attachment", step, phase)
			}
		}
	}
}

func TestTextArrivesWhenBlobDownloadFails(t *testing.T) {
	server, items := profiles(t, 2)
	id := putBlob(t, items[0], pngBlob)
	addNote(t, items[0].repo, "text", "Text", "hello "+cite(id), nil)
	items[0].sync(t)
	failing := &failSecondDownload{Client: engine.AdaptClient(server.Client())}
	items[1].client = failing
	items[1].restart()
	if err := items[1].engine.Sync(context.Background()); err == nil {
		t.Fatal("expected blob download failure")
	}
	note := libraryOf(t, items[1].repo).NoteByID("text")
	if note == nil || !strings.Contains(note.Body, "hello") {
		t.Fatal("text blocked by attachment")
	}
	items[1].client = engine.AdaptClient(server.Client())
	items[1].restart()
	items[1].sync(t)
	if !blobPresent(t, items[1], id) {
		t.Fatal("retry missed blob")
	}
}

func TestBlobQuotaPausesAfterText(t *testing.T) {
	_, items := profiles(t, 2)
	id := putBlob(t, items[0], append(pngBlob, bytes.Repeat([]byte{1}, 3000)...))
	addNote(t, items[0].repo, "quota", "Quota", cite(id), nil)
	items[0].client = quotaUpload{Client: items[0].client}
	items[0].restart()
	if err := items[0].engine.Sync(context.Background()); err == nil {
		t.Fatal("expected quota")
	}
	status, err := items[0].engine.Status(context.Background())
	if err != nil || status.Phase != "paused" || status.Reason != "quota" {
		t.Fatalf("%+v %v", status, err)
	}
	items[1].sync(t)
	if libraryOf(t, items[1].repo).NoteByID("quota") == nil {
		t.Fatal("text missing after quota")
	}
}

func TestJoinWithCodeReceivesBlob(t *testing.T) {
	server, items := profiles(t, 2)
	id := putBlob(t, items[0], pngBlob)
	addNote(t, items[0].repo, "join", "Join", cite(id), nil)
	syncAll(t, items...)
	late := openProfile(t, engine.AdaptClient(server.Client()))
	remote, err := late.client.GetLibrary(context.Background())
	if err != nil || remote == nil {
		t.Fatal(err)
	}
	code, err := items[0].secrets.LoadRecoveryCode()
	if err != nil {
		t.Fatal(err)
	}
	salt, err := base64.StdEncoding.DecodeString(remote.RecoverySalt)
	if err != nil {
		t.Fatal(err)
	}
	wrapped, err := base64.StdEncoding.DecodeString(remote.WrappedKey)
	if err != nil {
		t.Fatal(err)
	}
	key, err := synccrypto.Unwrap(code, salt, wrapped, synccrypto.RecoveryAAD{UserID: "user", LibraryID: remote.LibraryID, KeyID: remote.KeyID})
	if err != nil {
		t.Fatal(err)
	}
	if err := late.secrets.SaveLibraryKey(key); err != nil {
		t.Fatal(err)
	}
	if err := late.repo.EnableSync(context.Background(), "user", remote.LibraryID); err != nil {
		t.Fatal(err)
	}
	late.sync(t)
	if !blobPresent(t, late, id) {
		t.Fatal("joined device missed blob")
	}
}

func TestUnreferencedBlobDeletesAfterThirtyDaysAndReturns(t *testing.T) {
	clock := &stepClock{now: time.Unix(1_700_000_000, 0)}
	server := memory.NewServer(0)
	client := itemsClient(server)
	items := []*profile{openProfile(t, client), openProfile(t, client)}
	for _, item := range items {
		item.clock = clock
		item.restart()
	}
	activate(t, items, server)
	id := putBlob(t, items[0], pngBlob)
	addNote(t, items[0].repo, "keep", "Keep", cite(id), nil)
	syncAll(t, items...)
	editNote(t, items[0].repo, "keep", "no file")
	syncAll(t, items...)
	clock.advance(31 * 24 * time.Hour)
	syncAll(t, items...)
	rows, err := items[0].repo.ListSyncBlobs(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	deleted := false
	for _, row := range rows {
		if row.Deleted {
			deleted = true
		}
	}
	if !deleted {
		t.Fatal("blob still live")
	}
	if _, err := os.Stat(filepath.Join(items[0].dir, "attachments", id)); err != nil {
		t.Fatal("disk blob removed")
	}
	editNote(t, items[0].repo, "keep", cite(id))
	syncAll(t, items...)
	if !blobPresent(t, items[1], id) {
		t.Fatal("re-cited blob missing")
	}
}

func TestOldRevisionDoesNotReviveDeletedBlob(t *testing.T) {
	clock := &stepClock{now: time.Unix(1_700_000_000, 0)}
	server := memory.NewServer(0)
	client := itemsClient(server)
	items := []*profile{openProfile(t, client), openProfile(t, client)}
	for _, item := range items {
		item.clock = clock
		item.restart()
	}
	activate(t, items, server)
	id := putBlob(t, items[0], pngBlob)
	addNote(t, items[0].repo, "rev", "Rev", cite(id), nil)
	syncAll(t, items...)
	err := items[0].repo.UpdateLibrary(context.Background(), func(lib *domain.Library) (bool, error) {
		note := lib.NoteByID("rev")
		note.Revisions = append(note.Revisions, domain.Revision{Title: note.Title, Body: note.Body, SavedAt: 2})
		note.Body = "gone"
		note.UpdatedAt++
		return true, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	syncAll(t, items...)
	clock.advance(31 * 24 * time.Hour)
	syncAll(t, items...)
	syncAll(t, items...)
	rows, err := items[1].repo.ListSyncBlobs(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range rows {
		if !row.Deleted {
			t.Fatal("old revision revived blob")
		}
	}
}

func TestAlteredRemoteBlobStaysOffDisk(t *testing.T) {
	server, items := profiles(t, 2)
	id := putBlob(t, items[0], pngBlob)
	addNote(t, items[0].repo, "alt", "Alt", cite(id), nil)
	items[0].sync(t)
	items[1].client = &flipDownload{Client: engine.AdaptClient(server.Client())}
	items[1].restart()
	items[1].sync(t)
	if blobPresent(t, items[1], id) {
		t.Fatal("altered blob stored")
	}
	status, err := items[1].engine.Status(context.Background())
	if err != nil || status.Skipped == 0 || status.Phase == "paused" {
		t.Fatalf("%+v %v", status, err)
	}
}

func TestDamagedLocalBlobIsSkipped(t *testing.T) {
	_, items := profiles(t, 2)
	id := putBlob(t, items[0], pngBlob)
	addNote(t, items[0].repo, "bad", "Bad", cite(id), nil)
	if err := os.WriteFile(filepath.Join(items[0].dir, "attachments", id), []byte("damaged"), 0o600); err != nil {
		t.Fatal(err)
	}
	items[0].sync(t)
	status, err := items[0].engine.Status(context.Background())
	if err != nil || status.Skipped == 0 {
		t.Fatalf("%+v %v", status, err)
	}
	items[1].sync(t)
	if libraryOf(t, items[1].repo).NoteByID("bad") == nil {
		t.Fatal("text blocked")
	}
}

type countingFiles struct {
	engine.Files
	reads int
}

func (c *countingFiles) Read(id string) ([]byte, error) {
	c.reads++
	return c.Files.Read(id)
}

type blobDownloads struct {
	engine.Client
	calls int
}

func (c *blobDownloads) Download(ctx context.Context, libraryID string, ids []string) ([]engine.Object, error) {
	c.calls++
	return c.Client.Download(ctx, libraryID, ids)
}

func TestSettledBlobsAreNotReadAgainAfterAnEdit(t *testing.T) {
	_, items := profiles(t, 2)
	id := putBlob(t, items[0], pngBlob)
	edit := func(body string) {
		if err := items[0].repo.UpdateLibrary(context.Background(), func(lib *domain.Library) (bool, error) {
			lib.Notes = []domain.Note{{ID: "n", Title: "n", Body: body, Tags: []string{}, Status: domain.NoteStatusActive}}
			return true, nil
		}); err != nil {
			t.Fatal(err)
		}
	}
	files := &countingFiles{Files: items[0].files}
	sync := engine.New(items[0].repo, items[0].client, items[0].secrets, fixedSession{id: "user"}, items[0].clock, files, nil, nil)
	edit(cite(id))
	if err := sync.Sync(context.Background()); err != nil {
		t.Fatal(err)
	}
	first := files.reads
	edit(cite(id) + "\nmore")
	if err := sync.Sync(context.Background()); err != nil {
		t.Fatal(err)
	}
	if first != 1 || files.reads != first {
		t.Fatalf("reads %d then %d", first, files.reads)
	}
}

func TestRejectedRemoteBlobIsDownloadedOnce(t *testing.T) {
	_, items := profiles(t, 2)
	id := putBlob(t, items[0], pngBlob)
	if err := items[0].repo.UpdateLibrary(context.Background(), func(lib *domain.Library) (bool, error) {
		lib.Notes = []domain.Note{{ID: "n", Title: "n", Body: cite(id), Tags: []string{}, Status: domain.NoteStatusActive}}
		return true, nil
	}); err != nil {
		t.Fatal(err)
	}
	items[0].sync(t)
	counter := &blobDownloads{Client: &flipDownload{Client: items[1].client}}
	items[1].client = counter
	items[1].restart()
	for range 4 {
		if err := items[1].engine.Sync(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	status, err := items[1].engine.Status(context.Background())
	if err != nil || status.Skipped != 1 || status.Pending != 0 || blobPresent(t, items[1], id) {
		t.Fatalf("status %+v %v", status, err)
	}
	if counter.calls > 2 {
		t.Fatalf("downloads: %d", counter.calls)
	}
}
