package library

import (
	"context"
	"database/sql"
)

func (s *noteSave) deleteMissingNotes(ctx context.Context) error {
	kept := make(map[string]struct{}, len(s.lib.Notes))
	for i := range s.lib.Notes {
		kept[s.lib.Notes[i].ID] = struct{}{}
	}
	for id := range s.stored {
		if _, ok := kept[id]; ok {
			continue
		}
		if err := deleteNoteTx(ctx, s.tx, id, s.derivedOK); err != nil {
			return err
		}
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
