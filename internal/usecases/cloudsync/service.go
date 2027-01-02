package cloudsync

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"sync"

	"dotnote/internal/adapters/integrations/imageshrink"
	"dotnote/internal/platform/synccrypto"
	"dotnote/internal/usecases/cloudsync/engine"
	"github.com/google/uuid"
)

type setupSecret struct {
	key  synccrypto.LibraryKey
	code synccrypto.RecoveryCode
	id   string
}

func (setupSecret) Format(state fmt.State, verb rune) { _, _ = io.WriteString(state, "[REDACTED]") }

type Service struct {
	engine  *engine.Engine
	runner  *engine.Runner
	store   engine.Store
	client  engine.Client
	secrets engine.Secrets
	session engine.Session
	files   engine.Files
	mu      sync.Mutex
	setup   *setupSecret
}

func NewService(store engine.Store, client engine.Client, secrets engine.Secrets, session engine.Session, clock engine.Clock, files engine.Files, changed func(), status func(engine.Status)) *Service {
	syncEngine := engine.New(store, client, secrets, session, clock, files, changed, status)
	var aliases engine.AttachmentAliases
	if item, ok := store.(engine.AttachmentAliases); ok {
		aliases = item
	}
	syncEngine.UseImages(imageshrink.New(), storedCompression{store: store}, aliases)
	return &Service{engine: syncEngine, runner: engine.NewRunner(syncEngine, clock), store: store, client: client, secrets: secrets, session: session, files: files}
}

type storedCompression struct{ store engine.Store }

func (c storedCompression) Enabled() bool {
	reader, ok := c.store.(interface {
		SyncCompressImages(context.Context) (bool, error)
	})
	if !ok {
		return true
	}
	enabled, err := reader.SyncCompressImages(context.Background())
	if err != nil {
		return true
	}
	return enabled
}

func (s *Service) Start() { s.runner.Start() }

func (s *Service) Close() { s.runner.Close() }

func (s *Service) NotifyEdit() { s.runner.NotifyEdit() }

func (s *Service) NotifySession() { s.runner.NotifySession() }

func (s *Service) Status(ctx context.Context) (engine.Status, error) { return s.engine.Status(ctx) }

func (s *Service) user(ctx context.Context) (string, error) {
	userID, err := s.session.CurrentUserID(ctx)
	if err != nil || userID == "" {
		return "", engine.ErrSession
	}
	return userID, nil
}

func newLibraryID() string { return uuid.NewString() }

func wrapKey(key synccrypto.LibraryKey, code synccrypto.RecoveryCode, userID, libraryID string) (string, string, error) {
	salt, wrapped, err := synccrypto.Wrap(key, code, synccrypto.RecoveryAAD{UserID: userID, LibraryID: libraryID, KeyID: key.KeyID()})
	if err != nil {
		return "", "", err
	}
	return base64.StdEncoding.EncodeToString(salt), base64.StdEncoding.EncodeToString(wrapped), nil
}
