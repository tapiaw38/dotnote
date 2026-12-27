package library

import (
	"context"

	"dotnote/internal/adapters/datasources/libraryformat"
	"dotnote/internal/domain"
)

func (r *repository) ListLinkCandidates(ctx context.Context, filters ListLinkCandidatesFilterOptions) ([]domain.Note, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.check(); err != nil {
		return nil, err
	}
	address := fold("dotnote:" + filters.TargetID)
	if _, dirty := r.readMeta(ctx, "fts_dirty"); !dirty {
		if notes, err := r.queryNotes(ctx, `SELECT note_json FROM notes WHERE deleted_at IS NULL AND id IN (SELECT note_id FROM notes_fts WHERE notes_fts MATCH ?)`, ftsQuote(address)); err == nil {
			return notes, nil
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.derivedNote = "Search index unavailable; using canonical SQLite scan."
	return r.queryNotes(ctx, `SELECT note_json FROM notes WHERE deleted_at IS NULL AND instr(body_fold, ?) > 0`, address)
}

func (r *repository) queryNotes(ctx context.Context, query string, args ...any) ([]domain.Note, error) {
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	notes := []domain.Note{}
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		var note domain.Note
		if err := libraryformat.UnmarshalNote([]byte(raw), &note); err != nil {
			return nil, err
		}
		notes = append(notes, note)
	}
	return notes, rows.Err()
}
