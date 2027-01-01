package library

import (
	"context"
	"database/sql"

	"dotnote/internal/adapters/datasources/libraryformat"
	"dotnote/internal/domain"
)

func (r *repository) ListSyncPending(ctx context.Context) ([]domain.SyncPending, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.check(); err != nil {
		return nil, err
	}
	rows, err := r.db.QueryContext(ctx, `SELECT d.kind, d.id, d.stamp, COALESCE(e.revision, 0), COALESCE(e.base_json, '') FROM sync_dirty d LEFT JOIN sync_entities e ON e.kind=d.kind AND e.id=d.id ORDER BY d.stamp, d.kind, d.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	pending := []domain.SyncPending{}
	for rows.Next() {
		var item domain.SyncPending
		if err := rows.Scan(&item.Kind, &item.ID, &item.Stamp, &item.Revision, &item.BaseJSON); err != nil {
			return nil, err
		}
		pending = append(pending, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range pending {
		if err := loadPendingEntity(ctx, r.db, &pending[i]); err != nil {
			return nil, err
		}
	}
	return pending, nil
}

func loadPendingEntity(ctx context.Context, q queryer, item *domain.SyncPending) error {
	switch item.Kind {
	case domain.SyncKindNote:
		var raw string
		err := q.QueryRowContext(ctx, `SELECT note_json FROM notes WHERE id=?`, item.ID).Scan(&raw)
		if err == sql.ErrNoRows {
			return nil
		}
		if err != nil {
			return err
		}
		var note domain.Note
		if err := libraryformat.UnmarshalNote([]byte(raw), &note); err != nil {
			return err
		}
		item.Note = &note
	case domain.SyncKindNotebook:
		var raw string
		err := q.QueryRowContext(ctx, `SELECT notebook_json FROM notebooks WHERE id=?`, item.ID).Scan(&raw)
		if err == sql.ErrNoRows {
			return nil
		}
		if err != nil {
			return err
		}
		var book domain.Notebook
		if err := libraryformat.UnmarshalNotebook([]byte(raw), &book); err != nil {
			return err
		}
		item.Notebook = &book
	case domain.SyncKindTemplate:
		var raw string
		err := q.QueryRowContext(ctx, `SELECT template_json FROM templates WHERE id=?`, item.ID).Scan(&raw)
		if err == sql.ErrNoRows {
			return nil
		}
		if err != nil {
			return err
		}
		var tmpl domain.Template
		if err := libraryformat.UnmarshalTemplate([]byte(raw), &tmpl); err != nil {
			return err
		}
		item.Template = &tmpl
	}
	return nil
}
