package library

import "context"

func (r *repository) SaveSyncInflight(ctx context.Context, libraryID string, item SyncInflight) error {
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
	if _, err := tx.ExecContext(ctx, `INSERT INTO sync_inflight(kind,id,object_id,revision,content_json) VALUES(?,?,?,?,?) ON CONFLICT(kind,id) DO UPDATE SET object_id=excluded.object_id, revision=excluded.revision, content_json=excluded.content_json`, item.Kind, item.ID, item.ObjectID, item.Revision, item.ContentJSON); err != nil {
		return err
	}
	return tx.Commit()
}
