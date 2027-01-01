package engine_test

import (
	"context"
	"encoding/base64"
	"path/filepath"
	"sync"
	"testing"

	"dotnote/internal/adapters/datasources/attachments"
	"dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/adapters/datasources/templates"
	"dotnote/internal/adapters/integrations/synccloud"
	"dotnote/internal/adapters/integrations/synccloud/memory"
	"dotnote/internal/domain"
	"dotnote/internal/platform/synccrypto"
	"dotnote/internal/usecases/cloudsync/engine"
)

type fixedSession struct{ id string }

func (s fixedSession) CurrentUserID(context.Context) (string, error) { return s.id, nil }

type memSecrets struct {
	mu   sync.Mutex
	key  *synccrypto.LibraryKey
	code *synccrypto.RecoveryCode
}

func (s *memSecrets) SaveLibraryKey(key synccrypto.LibraryKey) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.key = &key
	return nil
}
func (s *memSecrets) LoadLibraryKey() (synccrypto.LibraryKey, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.key == nil {
		return synccrypto.LibraryKey{}, synccloud.ErrKeyring
	}
	return *s.key, nil
}
func (s *memSecrets) DeleteLibraryKey() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.key = nil
	return nil
}
func (s *memSecrets) SaveRecoveryCode(code synccrypto.RecoveryCode) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.code = &code
	return nil
}
func (s *memSecrets) LoadRecoveryCode() (synccrypto.RecoveryCode, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.code == nil {
		return synccrypto.RecoveryCode{}, synccloud.ErrKeyring
	}
	return *s.code, nil
}
func (s *memSecrets) DeleteRecoveryCode() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.code = nil
	return nil
}

type profile struct {
	dir     string
	repo    library.Repository
	files   attachments.Repository
	secrets *memSecrets
	engine  *engine.Engine
	client  engine.Client
	clock   engine.Clock
}

func openProfile(t *testing.T, client engine.Client) *profile {
	t.Helper()
	dir := t.TempDir()
	repo, err := library.OpenRepository(context.Background(), dir, filepath.Join(dir, "notes.json"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = repo.Close() })
	if err := repo.Initialize(context.Background(), templates.StarterLibrary()); err != nil {
		t.Fatal(err)
	}
	secrets := &memSecrets{}
	item := &profile{dir: dir, repo: repo, files: attachments.New(dir), secrets: secrets, client: client, clock: engine.RealClock{}}
	item.engine = engine.New(repo, client, secrets, fixedSession{id: "user"}, item.clock, item.files, nil, nil)
	return item
}

func (p *profile) restart() {
	p.engine = engine.New(p.repo, p.client, p.secrets, fixedSession{id: "user"}, p.clock, p.files, nil, nil)
}

func (p *profile) sync(t *testing.T) {
	t.Helper()
	if err := p.engine.Sync(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func createCloud(t *testing.T, client engine.Client, secrets *memSecrets) (synccrypto.LibraryKey, synccrypto.RecoveryCode, string) {
	t.Helper()
	key, err := synccrypto.GenerateLibraryKey()
	if err != nil {
		t.Fatal(err)
	}
	code, err := synccrypto.GenerateRecoveryCode()
	if err != nil {
		t.Fatal(err)
	}
	libraryID := "11111111-1111-4111-8111-111111111111"
	salt, wrapped, err := synccrypto.Wrap(key, code, synccrypto.RecoveryAAD{UserID: "user", LibraryID: libraryID, KeyID: key.KeyID()})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.CreateLibrary(context.Background(), engine.RemoteLibrary{LibraryID: libraryID, KeyID: key.KeyID(), RecoverySalt: base64.StdEncoding.EncodeToString(salt), WrappedKey: base64.StdEncoding.EncodeToString(wrapped)}); err != nil {
		t.Fatal(err)
	}
	if err := secrets.SaveLibraryKey(key); err != nil {
		t.Fatal(err)
	}
	if err := secrets.SaveRecoveryCode(code); err != nil {
		t.Fatal(err)
	}
	return key, code, libraryID
}

func activate(t *testing.T, profiles []*profile, server *memory.Server) synccrypto.RecoveryCode {
	t.Helper()
	client := engine.AdaptClient(server.Client())
	_, code, libraryID := createCloud(t, client, profiles[0].secrets)
	if err := profiles[0].repo.EnableSync(context.Background(), "user", libraryID); err != nil {
		t.Fatal(err)
	}
	profiles[0].sync(t)
	for _, item := range profiles[1:] {
		key, err := profiles[0].secrets.LoadLibraryKey()
		if err != nil {
			t.Fatal(err)
		}
		if err := item.secrets.SaveLibraryKey(key); err != nil {
			t.Fatal(err)
		}
		if err := item.secrets.SaveRecoveryCode(code); err != nil {
			t.Fatal(err)
		}
		if err := item.repo.EnableSync(context.Background(), "user", libraryID); err != nil {
			t.Fatal(err)
		}
		item.sync(t)
	}
	return code
}

func syncAll(t *testing.T, profiles ...*profile) {
	t.Helper()
	for round := 0; round < 8; round++ {
		for _, item := range profiles {
			if err := item.engine.Sync(context.Background()); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func libraryOf(t *testing.T, repo library.Repository) *domain.Library {
	t.Helper()
	lib, err := repo.GetLibrary(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return lib
}

func addNote(t *testing.T, repo library.Repository, id, title, body string, notebook *string) {
	t.Helper()
	err := repo.UpdateLibrary(context.Background(), func(lib *domain.Library) (bool, error) {
		lib.Notes = append(lib.Notes, domain.Note{ID: id, NotebookID: notebook, Title: title, Body: body, Tags: []string{}, Status: domain.NoteStatusActive, UpdatedAt: 10})
		return true, nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func editNote(t *testing.T, repo library.Repository, id, body string) {
	t.Helper()
	err := repo.UpdateLibrary(context.Background(), func(lib *domain.Library) (bool, error) {
		note := lib.NoteByID(id)
		if note == nil {
			t.Fatalf("missing %s", id)
		}
		note.Body = body
		note.UpdatedAt++
		return true, nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func sameLibraries(t *testing.T, profiles ...*profile) {
	t.Helper()
	base := libraryOf(t, profiles[0].repo)
	for _, item := range profiles[1:] {
		other := libraryOf(t, item.repo)
		if len(base.Notes) != len(other.Notes) || len(base.Notebooks) != len(other.Notebooks) || len(base.Templates) != len(other.Templates) {
			t.Fatalf("size %d/%d notes", len(base.Notes), len(other.Notes))
		}
		for _, note := range base.Notes {
			found := other.NoteByID(note.ID)
			if found == nil || !domain.SyncNoteEqual(note, *found) {
				t.Fatalf("note %s differs", note.ID)
			}
		}
		for _, book := range base.Notebooks {
			found := other.NotebookByID(book.ID)
			if found == nil || !domain.SyncNotebookEqual(book, *found) {
				t.Fatalf("notebook %s differs", book.ID)
			}
		}
	}
}

func pendingCount(t *testing.T, repo library.Repository) int {
	t.Helper()
	items, err := repo.ListSyncPending(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return len(items)
}
