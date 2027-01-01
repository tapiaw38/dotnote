package library

import (
	"context"

	"dotnote/internal/domain"
)

func (r *repository) ListSyncBases(ctx context.Context) ([]domain.SyncBase, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.check(); err != nil {
		return nil, err
	}
	rows, err := r.db.QueryContext(ctx, `SELECT kind, id, revision, base_json FROM sync_entities ORDER BY kind, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	bases := []domain.SyncBase{}
	for rows.Next() {
		var base domain.SyncBase
		if err := rows.Scan(&base.Kind, &base.ID, &base.Revision, &base.BaseJSON); err != nil {
			return nil, err
		}
		bases = append(bases, base)
	}
	return bases, rows.Err()
}
