package bootstrap

import (
	"context"
	"sync"
	"time"

	"dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/domain"
)

type syncObserver struct {
	library.Repository
	mu       sync.RWMutex
	listener func()
}

func (o *syncObserver) setListener(fn func()) { o.mu.Lock(); o.listener = fn; o.mu.Unlock() }
func (o *syncObserver) notify() {
	o.mu.RLock()
	fn := o.listener
	o.mu.RUnlock()
	if fn != nil {
		fn()
	}
}
func (o *syncObserver) SaveLibrary(ctx context.Context, lib *domain.Library) error {
	err := o.Repository.SaveLibrary(ctx, lib)
	if err == nil {
		o.notify()
	}
	return err
}
func (o *syncObserver) UpdateLibrary(ctx context.Context, change func(*domain.Library) (bool, error)) error {
	err := o.Repository.UpdateLibrary(ctx, change)
	if err == nil {
		o.notify()
	}
	return err
}
func (o *syncObserver) UpdateNoteText(ctx context.Context, id string, now time.Time, change func(*domain.Note) error) error {
	err := o.Repository.UpdateNoteText(ctx, id, now, change)
	if err == nil {
		o.notify()
	}
	return err
}
func (o *syncObserver) WriteRaw(ctx context.Context, raw []byte) error {
	err := o.Repository.WriteRaw(ctx, raw)
	if err == nil {
		o.notify()
	}
	return err
}
func (o *syncObserver) RestoreSnapshotBytes(ctx context.Context, raw []byte) error {
	err := o.Repository.RestoreSnapshotBytes(ctx, raw)
	if err == nil {
		o.notify()
	}
	return err
}
