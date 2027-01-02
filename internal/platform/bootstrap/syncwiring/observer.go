package syncwiring

import (
	"context"
	"sync"
	"time"

	"dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/domain"
)

type Observer struct {
	library.Repository
	mu              sync.RWMutex
	listener        func()
	cleanupListener func()
}

func New(repository library.Repository) *Observer {
	return &Observer{Repository: repository}
}

func (o *Observer) SetListener(fn func()) {
	o.mu.Lock()
	o.listener = fn
	o.mu.Unlock()
}

func (o *Observer) SetCleanupListener(fn func()) {
	o.mu.Lock()
	o.cleanupListener = fn
	o.mu.Unlock()
}

func (o *Observer) notify() {
	o.mu.RLock()
	fn, cleanup := o.listener, o.cleanupListener
	o.mu.RUnlock()
	if fn != nil {
		fn()
	}
	if cleanup != nil {
		cleanup()
	}
}

func (o *Observer) PurgeTrash(ctx context.Context, now time.Time) error {
	err := o.Repository.PurgeTrash(ctx, now)
	if err == nil {
		o.notify()
	}
	return err
}

func (o *Observer) SaveLibrary(ctx context.Context, lib *domain.Library) error {
	err := o.Repository.SaveLibrary(ctx, lib)
	if err == nil {
		o.notify()
	}
	return err
}

func (o *Observer) UpdateLibrary(ctx context.Context, change func(*domain.Library) (bool, error)) error {
	err := o.Repository.UpdateLibrary(ctx, change)
	if err == nil {
		o.notify()
	}
	return err
}

func (o *Observer) UpdateNoteText(ctx context.Context, id string, now time.Time, change func(*domain.Note) error) error {
	err := o.Repository.UpdateNoteText(ctx, id, now, change)
	if err == nil {
		o.notify()
	}
	return err
}

func (o *Observer) WriteRaw(ctx context.Context, raw []byte) error {
	err := o.Repository.WriteRaw(ctx, raw)
	if err == nil {
		o.notify()
	}
	return err
}

func (o *Observer) RestoreSnapshotBytes(ctx context.Context, raw []byte) error {
	err := o.Repository.RestoreSnapshotBytes(ctx, raw)
	if err == nil {
		o.notify()
	}
	return err
}
