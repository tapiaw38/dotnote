package syncwiring

import "context"

func (o *Observer) SyncCompressImages(ctx context.Context) (bool, error) {
	if store, ok := o.Repository.(interface {
		SyncCompressImages(context.Context) (bool, error)
	}); ok {
		return store.SyncCompressImages(ctx)
	}
	return true, nil
}

func (o *Observer) SaveSyncCompressImages(ctx context.Context, enabled bool) error {
	if store, ok := o.Repository.(interface {
		SaveSyncCompressImages(context.Context, bool) error
	}); ok {
		return store.SaveSyncCompressImages(ctx, enabled)
	}
	return nil
}

func (o *Observer) ListAttachmentAliases(ctx context.Context) (map[string]string, error) {
	if store, ok := o.Repository.(interface {
		ListAttachmentAliases(context.Context) (map[string]string, error)
	}); ok {
		return store.ListAttachmentAliases(ctx)
	}
	return map[string]string{}, nil
}
