package library

import "context"

func (r *repository) ListAttachmentAliases(ctx context.Context) (map[string]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.check(); err != nil {
		return nil, err
	}
	rows, err := r.db.QueryContext(ctx, `SELECT source_id, stored_id FROM attachment_aliases`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var source, stored string
		if err := rows.Scan(&source, &stored); err != nil {
			return nil, err
		}
		out[source] = stored
	}
	return out, rows.Err()
}
