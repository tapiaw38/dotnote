package library

import (
	"context"
	"database/sql"
	"encoding/json"

	"dotnote/internal/domain"
)

func writeStarterIDsTx(ctx context.Context, tx *sql.Tx, lib *domain.Library) error {
	notes := make([]string, 0, len(lib.Notes))
	for _, note := range lib.Notes {
		notes = append(notes, note.ID)
	}
	books := make([]string, 0, len(lib.Notebooks))
	for _, book := range lib.Notebooks {
		books = append(books, book.ID)
	}
	noteJSON, err := json.Marshal(notes)
	if err != nil {
		return err
	}
	bookJSON, err := json.Marshal(books)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT OR REPLACE INTO meta(key,value) VALUES('sync_starter_notes',?),('sync_starter_notebooks',?)`, string(noteJSON), string(bookJSON))
	return err
}

func (r *repository) StarterIDs(ctx context.Context) ([]string, []string, error) {
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.check(); err != nil {
		return nil, nil, err
	}
	notes, err := readIDList(r, ctx, "sync_starter_notes")
	if err != nil {
		return nil, nil, err
	}
	books, err := readIDList(r, ctx, "sync_starter_notebooks")
	if err != nil {
		return nil, nil, err
	}
	return notes, books, nil
}

func readIDList(r *repository, ctx context.Context, key string) ([]string, error) {
	raw, ok := r.readMeta(ctx, key)
	if !ok || raw == "" {
		return nil, nil
	}
	var ids []string
	if err := json.Unmarshal([]byte(raw), &ids); err != nil {
		return nil, err
	}
	return ids, nil
}
