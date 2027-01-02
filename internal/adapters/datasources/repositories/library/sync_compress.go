package library

import (
	"context"
	"strconv"
)

func (r *repository) SyncCompressImages(ctx context.Context) (bool, error) {
	if err := ctx.Err(); err != nil {
		return true, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.check(); err != nil {
		return true, err
	}
	raw, ok := r.readMeta(ctx, "sync_compress_images")
	if !ok || raw == "" {
		return true, nil
	}
	value, err := strconv.ParseBool(raw)
	if err != nil {
		return true, nil
	}
	return value, nil
}

func (r *repository) SaveSyncCompressImages(ctx context.Context, enabled bool) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.writeMu.Lock()
	defer r.writeMu.Unlock()
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.check(); err != nil {
		return err
	}
	_, err := r.db.ExecContext(ctx, `INSERT OR REPLACE INTO meta(key,value) VALUES('sync_compress_images',?)`, strconv.FormatBool(enabled))
	return err
}
