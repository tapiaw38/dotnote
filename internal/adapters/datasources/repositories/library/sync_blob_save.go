package library

import "context"

func (r *repository) SaveSyncBlob(ctx context.Context, libraryID string, item SyncBlob) error {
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
	deleted := 0
	if item.Deleted {
		deleted = 1
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO sync_blobs(entity_id, revision, object_id, deleted, unreferenced_since) VALUES(?,?,?,?,?) ON CONFLICT(entity_id) DO UPDATE SET revision=excluded.revision, object_id=excluded.object_id, deleted=excluded.deleted, unreferenced_since=excluded.unreferenced_since WHERE excluded.revision > sync_blobs.revision`, item.EntityID, item.Revision, item.ObjectID, deleted, item.UnreferencedSince); err != nil {
		return err
	}
	return tx.Commit()
}
