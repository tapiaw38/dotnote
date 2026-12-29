package library

import (
	"context"
	"database/sql"
)

func (r *repository) deleteMissingNotesLocked(ctx context.Context, save *noteSave) error {
	if !save.added && len(save.lib.Notes) == len(r.states) {
		return nil
	}
	seen := make(map[string]struct{}, len(save.lib.Notes))
	for i := range save.lib.Notes {
		seen[save.lib.Notes[i].ID] = struct{}{}
	}
	for id := range r.states {
		if _, ok := seen[id]; ok {
			continue
		}
		if err := deleteNoteTx(ctx, save.tx, id, save.derivedOK); err != nil {
			return err
		}
		save.deleted = append(save.deleted, id)
	}
	return nil
}

func deleteNoteTx(ctx context.Context, tx *sql.Tx, id string, derivedOK bool) error {
	if derivedOK {
		if err := uncountNote(ctx, tx, id); err != nil {
			return err
		}
	}
	var rowID int64
	if _, err := readIfPresent(tx.QueryRowContext(ctx, `SELECT rowid FROM notes WHERE id = ?`, id), &rowID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM notes WHERE id = ?`, id); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM tags WHERE note_id = ?`, id); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM revisions WHERE note_id = ?`, id); err != nil {
		return err
	}
	if rowID != 0 {
		if _, err := tx.ExecContext(ctx, `DELETE FROM notes_fts WHERE rowid = ?`, rowID); err != nil && derivedOK {
			return err
		}
	}
	return nil
}
