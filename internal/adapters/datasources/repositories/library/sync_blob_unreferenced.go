package library

import "context"

func (r *repository) SetSyncBlobUnreferenced(ctx context.Context, libraryID, entityID string, since int64) error {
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
	if _, err := tx.ExecContext(ctx, `UPDATE sync_blobs SET unreferenced_since=? WHERE entity_id=?`, since, entityID); err != nil {
		return err
	}
	return tx.Commit()
}
