package engine

import "context"

type compressionStore interface {
	SyncCompressImages(context.Context) (bool, error)
	SaveSyncCompressImages(context.Context, bool) error
}

func (e *Engine) compressImages(ctx context.Context) bool {
	store, ok := e.store.(compressionStore)
	if !ok {
		return true
	}
	enabled, err := store.SyncCompressImages(ctx)
	if err != nil {
		return true
	}
	return enabled
}

func (e *Engine) rememberCompression(ctx context.Context, enabled *bool) {
	if enabled == nil {
		return
	}
	store, ok := e.store.(compressionStore)
	if !ok {
		return
	}
	_ = store.SaveSyncCompressImages(ctx, *enabled)
}

func (e *Engine) PublishStatus() { e.emit() }
