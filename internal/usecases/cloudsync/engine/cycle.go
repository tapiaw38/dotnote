package engine

import (
	"context"
	"errors"

	"dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/domain"
)

func (e *Engine) Sync(ctx context.Context) error {
	e.cycle.Lock()
	defer e.cycle.Unlock()
	ctx, cancel := context.WithCancel(ctx)
	e.mu.Lock()
	e.cycleCancel = cancel
	e.mu.Unlock()
	defer func() {
		cancel()
		e.mu.Lock()
		e.cycleCancel = nil
		e.mu.Unlock()
	}()
	return e.syncLocked(ctx)
}

func (e *Engine) syncLocked(ctx context.Context) error {
	state, err := e.store.SyncState(ctx)
	if err != nil {
		return e.fail(classify(err))
	}
	if !state.Enabled {
		e.setPhase("off", "")
		return nil
	}
	e.setPhase("syncing", "")
	err = e.runCycle(ctx, state)
	if err == nil {
		now := e.clock.Now().UnixMilli()
		if saveErr := e.store.SaveLastSyncedAt(ctx, state.LibraryID, now); saveErr != nil && !errors.Is(saveErr, library.ErrSyncInactive) {
			return e.fail(classify(saveErr))
		}
		e.setPhase("idle", "")
		return nil
	}
	return e.fail(err)
}

func (e *Engine) fail(err error) error {
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) || errors.Is(err, library.ErrSyncInactive) {
		e.setPhase("idle", "")
		return err
	}
	err = classify(err)
	var stopped halt
	if errors.As(err, &stopped) && stopped.temporary {
		e.setPhase("retrying", "")
		return err
	}
	reason := "unknown"
	if errors.As(err, &stopped) {
		reason = stopped.reason
	}
	e.setPhase("paused", reason)
	return err
}

func (e *Engine) runCycle(ctx context.Context, state domain.SyncState) error {
	userID, err := e.session.CurrentUserID(ctx)
	if err != nil || userID == "" {
		return pause("session")
	}
	if state.UserID != userID {
		return pause("account_changed")
	}
	key, err := e.loadKey()
	if err != nil {
		return err
	}
	remote, err := e.client.GetLibrary(ctx)
	if err != nil {
		return classify(err)
	}
	if remote == nil {
		return pause("library_missing")
	}
	if remote.LibraryID != state.LibraryID {
		return pause("library_changed")
	}
	if remote.KeyID != key.KeyID() {
		return pause("key")
	}
	if remote.LastSeq < state.Cursor {
		return pause("library_changed")
	}
	e.rememberCompression(ctx, remote.CompressImages)
	skipped := 0
	dirty, err := e.store.CountSyncPending(ctx)
	if err != nil {
		return err
	}
	if dirty > 0 {
		e.touchBlobs()
	}
	for round := 0; round < 5; round++ {
		changed, err := e.pull(ctx, state, userID, key)
		if err != nil {
			return err
		}
		if changed {
			e.touchBlobs()
		}
		if changed && e.changed != nil {
			e.changed()
		}
		conflict, roundSkipped, err := e.push(ctx, state, userID, key)
		skipped = roundSkipped
		if err != nil {
			return err
		}
		if !conflict {
			e.mu.Lock()
			e.skipped = skipped
			e.mu.Unlock()
			downloaded, blobErr := e.syncAttachments(ctx, state, userID, key)
			if downloaded && e.changed != nil {
				e.changed()
			}
			return blobErr
		}
		state, err = e.store.SyncState(ctx)
		if err != nil {
			return err
		}
	}
	e.mu.Lock()
	e.skipped = skipped
	e.mu.Unlock()
	return temporary()
}
