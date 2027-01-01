package library

import (
	"context"
	"strconv"
)

func (r *repository) LastSyncedAt(ctx context.Context) (*int64, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.check(); err != nil {
		return nil, err
	}
	raw, ok := r.readMeta(ctx, "sync_last_synced")
	if !ok || raw == "" {
		return nil, nil
	}
	value, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return nil, err
	}
	return &value, nil
}
