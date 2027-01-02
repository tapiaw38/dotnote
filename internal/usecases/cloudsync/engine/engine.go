package engine

import (
	"context"
	"sync"

	"dotnote/internal/platform/synccrypto"
)

type Engine struct {
	store       Store
	client      Client
	secrets     Secrets
	session     Session
	clock       Clock
	files       Files
	shrinker    ImageShrinker
	compression ImageCompression
	aliases     AttachmentAliases
	changed     func()
	status      func(Status)
	mu          sync.Mutex
	cycle       sync.Mutex
	phase       string
	reason      string
	skipped     int
	blobPending int
	blobSkipped int
	blobDirty   bool
	blobBad     map[string]int64
	blobAt      int64
	unusedSent  string
	unusedKnown bool
	cycleCancel context.CancelFunc
}

func New(store Store, client Client, secrets Secrets, session Session, clock Clock, files Files, changed func(), status func(Status)) *Engine {
	if clock == nil {
		clock = RealClock{}
	}
	return &Engine{store: store, client: client, secrets: secrets, session: session, clock: clock, files: files, changed: changed, status: status, phase: "off", blobDirty: true, blobBad: map[string]int64{}}
}

func (e *Engine) UseImages(shrinker ImageShrinker, compression ImageCompression, aliases AttachmentAliases) {
	e.shrinker = shrinker
	e.compression = compression
	e.aliases = aliases
}

func (e *Engine) Status(ctx context.Context) (Status, error) {
	state, err := e.store.SyncState(ctx)
	if err != nil {
		return Status{}, err
	}
	e.mu.Lock()
	status := Status{Phase: e.phase, Reason: e.reason, Skipped: e.skipped + e.blobSkipped}
	blobPending := e.blobPending
	e.mu.Unlock()
	if !state.Enabled {
		status.Phase = "off"
		status.Reason = ""
		return status, nil
	}
	if status.Phase == "off" || status.Phase == "" {
		status.Phase = "idle"
	}
	pending, err := e.store.CountSyncPending(ctx)
	if err != nil {
		return Status{}, err
	}
	status.Pending = pending + blobPending
	conflicts, err := e.store.CountSyncConflicts(ctx)
	if err != nil {
		return Status{}, err
	}
	status.Conflicts = conflicts
	synced, err := e.store.LastSyncedAt(ctx)
	if err != nil {
		return Status{}, err
	}
	status.LastSyncedAt = synced
	status.CompressImages = e.compressImages(ctx)
	return status, nil
}

func (e *Engine) setPhase(phase, reason string) {
	e.mu.Lock()
	e.phase = phase
	e.reason = reason
	e.mu.Unlock()
	e.emit()
}

func (e *Engine) emit() {
	if e.status == nil {
		return
	}
	status, err := e.Status(context.Background())
	if err != nil {
		return
	}
	e.status(status)
}

func (e *Engine) loadKey() (synccrypto.LibraryKey, error) {
	key, err := e.secrets.LoadLibraryKey()
	if err != nil {
		return synccrypto.LibraryKey{}, pause("keyring")
	}
	return key, nil
}

func (e *Engine) Hold(fn func() error) error {
	e.mu.Lock()
	cancel := e.cycleCancel
	e.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	e.cycle.Lock()
	defer e.cycle.Unlock()
	return fn()
}
