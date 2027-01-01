package library

import "context"

func (r *repository) ListSyncBlobs(ctx context.Context) ([]SyncBlob, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.check(); err != nil {
		return nil, err
	}
	rows, err := r.db.QueryContext(ctx, `SELECT entity_id, revision, object_id, deleted, unreferenced_since FROM sync_blobs ORDER BY entity_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []SyncBlob{}
	for rows.Next() {
		var item SyncBlob
		var deleted int
		if err := rows.Scan(&item.EntityID, &item.Revision, &item.ObjectID, &deleted, &item.UnreferencedSince); err != nil {
			return nil, err
		}
		item.Deleted = deleted != 0
		items = append(items, item)
	}
	return items, rows.Err()
}
