//go:build !android && !ios

package wailsadapter

import (
	"context"
	"sync"

	"dotnote/internal/usecases/cloudsync"
	"dotnote/internal/usecases/cloudsync/engine"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type syncEvents struct {
	mu  sync.RWMutex
	ctx context.Context
}

func (e *syncEvents) set(ctx context.Context) { e.mu.Lock(); e.ctx = ctx; e.mu.Unlock() }
func (e *syncEvents) emit(name string, value ...interface{}) {
	e.mu.RLock()
	ctx := e.ctx
	e.mu.RUnlock()
	if ctx != nil {
		runtime.EventsEmit(ctx, name, value...)
	}
}
func (e *syncEvents) changed() { e.emit("library:changed") }
func (e *syncEvents) status(status engine.Status) {
	e.emit("sync:status", cloudsync.StatusOutputData{CompressImages: status.CompressImages, Phase: status.Phase, Reason: status.Reason, LastSyncedAt: status.LastSyncedAt, Pending: status.Pending, Conflicts: status.Conflicts, Skipped: status.Skipped})
}
