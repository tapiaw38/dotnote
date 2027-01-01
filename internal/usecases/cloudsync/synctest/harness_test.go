package synctest

import (
	"context"
	"encoding/base64"
	"path/filepath"
	"sync"
	"testing"

	"dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/adapters/integrations/synccloud"
	"dotnote/internal/adapters/integrations/synccloud/memory"
	"dotnote/internal/domain"
	"dotnote/internal/platform/synccrypto"
	"dotnote/internal/usecases/cloudsync/engine"
)

var ctx = context.Background()

const libraryID = "11111111-1111-4111-8111-111111111111"

type session struct{ id string }

func (s *session) CurrentUserID(context.Context) (string, error) { return s.id, nil }

type secrets struct {
	mu   sync.Mutex
	key  *synccrypto.LibraryKey
	code *synccrypto.RecoveryCode
}

func (s *secrets) SaveLibraryKey(k synccrypto.LibraryKey) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.key = &k
	return nil
}
func (s *secrets) LoadLibraryKey() (synccrypto.LibraryKey, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.key == nil {
		return synccrypto.LibraryKey{}, synccloud.ErrKeyring
	}
	return *s.key, nil
}
func (s *secrets) DeleteLibraryKey() error { s.mu.Lock(); defer s.mu.Unlock(); s.key = nil; return nil }
func (s *secrets) SaveRecoveryCode(c synccrypto.RecoveryCode) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.code = &c
	return nil
}
func (s *secrets) LoadRecoveryCode() (synccrypto.RecoveryCode, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.code == nil {
		return synccrypto.RecoveryCode{}, synccloud.ErrKeyring
	}
	return *s.code, nil
}
func (s *secrets) DeleteRecoveryCode() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.code = nil
	return nil
}

type peer struct {
	repo    library.Repository
	client  engine.Client
	secrets *secrets
	session *session
	engine  *engine.Engine
}

func newPeer(t *testing.T, client engine.Client) *peer {
	t.Helper()
	dir := t.TempDir()
	repo, err := library.OpenRepository(ctx, dir, filepath.Join(dir, "notes.json"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = repo.Close() })
	if err := repo.Initialize(ctx, &domain.Library{}); err != nil {
		t.Fatal(err)
	}
	p := &peer{repo: repo, client: client, secrets: &secrets{}, session: &session{id: "user"}}
	p.restart()
	return p
}

func (p *peer) restart() {
	p.engine = engine.New(p.repo, p.client, p.secrets, p.session, engine.RealClock{}, nil, nil, nil)
}

func group(t *testing.T, count int) (*memory.Server, []*peer) {
	t.Helper()
	server := memory.NewServer(0)
	client := engine.AdaptClient(server.Client())
	key, err := synccrypto.GenerateLibraryKey()
	if err != nil {
		t.Fatal(err)
	}
	code, err := synccrypto.GenerateRecoveryCode()
	if err != nil {
		t.Fatal(err)
	}
	salt, wrapped, err := synccrypto.Wrap(key, code, synccrypto.RecoveryAAD{UserID: "user", LibraryID: libraryID, KeyID: key.KeyID()})
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.CreateLibrary(ctx, engine.RemoteLibrary{LibraryID: libraryID, KeyID: key.KeyID(), RecoverySalt: base64.StdEncoding.EncodeToString(salt), WrappedKey: base64.StdEncoding.EncodeToString(wrapped)})
	if err != nil {
		t.Fatal(err)
	}
	peers := make([]*peer, count)
	for i := range peers {
		peers[i] = newPeer(t, client)
		_ = peers[i].secrets.SaveLibraryKey(key)
		_ = peers[i].secrets.SaveRecoveryCode(code)
		if err := peers[i].repo.EnableSync(ctx, "user", libraryID); err != nil {
			t.Fatal(err)
		}
		if err := peers[i].engine.Sync(ctx); err != nil {
			t.Fatal(err)
		}
	}
	return server, peers
}

func snapshot(t *testing.T, p *peer) *domain.Library {
	t.Helper()
	lib, err := p.repo.GetLibrary(ctx)
	if err != nil {
		t.Fatal(err)
	}
	return lib
}

func update(t *testing.T, p *peer, f func(*domain.Library)) {
	t.Helper()
	if err := p.repo.UpdateLibrary(ctx, func(lib *domain.Library) (bool, error) { f(lib); return true, nil }); err != nil {
		t.Fatal(err)
	}
}

func settle(t *testing.T, peers []*peer) {
	t.Helper()
	for round := 0; round < 8; round++ {
		for _, p := range peers {
			if err := p.engine.Sync(ctx); err != nil {
				t.Fatalf("round %d: %v", round, err)
			}
		}
	}
}
