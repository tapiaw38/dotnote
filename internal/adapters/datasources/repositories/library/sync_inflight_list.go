package library

import "context"

func (r *repository) ListSyncInflight(ctx context.Context) ([]SyncInflight, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.check(); err != nil {
		return nil, err
	}
	rows, err := r.db.QueryContext(ctx, `SELECT kind, id, object_id, revision, content_json FROM sync_inflight ORDER BY kind, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []SyncInflight{}
	for rows.Next() {
		var item SyncInflight
		if err := rows.Scan(&item.Kind, &item.ID, &item.ObjectID, &item.Revision, &item.ContentJSON); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
