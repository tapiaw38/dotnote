package library

import "context"

func (r *repository) ClearSyncInflight(ctx context.Context, kind, id string) error {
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
	_, err := r.db.ExecContext(ctx, `DELETE FROM sync_inflight WHERE kind=? AND id=?`, kind, id)
	return err
}
