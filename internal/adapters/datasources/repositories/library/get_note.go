package library

import (
	"context"
	"database/sql"
	"errors"

	"dotnote/internal/adapters/datasources/libraryformat"
	"dotnote/internal/domain"

	_ "modernc.org/sqlite"
)

func (r *repository) GetNote(ctx context.Context, filters GetNoteFilterOptions) (*domain.Note, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.check(); err != nil {
		return nil, err
	}
	var raw []byte
	if err := r.db.QueryRowContext(ctx, `SELECT note_json FROM notes WHERE id=?`, filters.ID).Scan(&raw); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	var note domain.Note
	if err := libraryformat.UnmarshalNote(raw, &note); err != nil {
		return nil, err
	}
	return &note, nil
}
