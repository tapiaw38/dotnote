package library

import "context"

func (r *repository) CountSyncConflicts(ctx context.Context) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.check(); err != nil {
		return 0, err
	}
	var notes, templates int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM notes WHERE json_extract(note_json, '$.conflictCopy') = 1`).Scan(&notes); err != nil {
		return 0, err
	}
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM templates WHERE substr(json_extract(template_json, '$.title'), -18) = ' (conflicted copy)'`).Scan(&templates); err != nil {
		return 0, err
	}
	return notes + templates, nil
}
