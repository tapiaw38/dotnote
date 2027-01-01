package library

import "context"

func (r *repository) ConfirmSync(ctx context.Context, libraryID, kind, id string, stamp, revision int64, baseJSON string) error {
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
	if _, err := tx.ExecContext(ctx, `INSERT INTO sync_entities(kind,id,revision,base_json) VALUES(?,?,?,?) ON CONFLICT(kind,id) DO UPDATE SET revision=excluded.revision, base_json=excluded.base_json`, kind, id, revision, baseJSON); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM sync_dirty WHERE kind=? AND id=? AND stamp=?`, kind, id, stamp); err != nil {
		return err
	}
	return tx.Commit()
}
