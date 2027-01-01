package library

import (
	"context"
	"strconv"
)

func (r *repository) AdvanceSyncCursor(ctx context.Context, libraryID string, cursor int64) error {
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
	if _, err := tx.ExecContext(ctx, `INSERT OR REPLACE INTO meta(key,value) VALUES('sync_cursor',?)`, strconv.FormatInt(cursor, 10)); err != nil {
		return err
	}
	return tx.Commit()
}
