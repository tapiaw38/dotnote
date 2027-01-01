package library

import (
	"context"
	"strconv"
)

func (r *repository) SaveLastSyncedAt(ctx context.Context, libraryID string, at int64) error {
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
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := requireSyncTx(ctx, tx, libraryID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT OR REPLACE INTO meta(key,value) VALUES('sync_last_synced',?)`, strconv.FormatInt(at, 10)); err != nil {
		return err
	}
	return tx.Commit()
}
