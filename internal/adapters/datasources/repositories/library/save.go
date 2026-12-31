package library

import (
	"context"
	"database/sql"
	"dotnote/internal/domain"

	_ "modernc.org/sqlite"
)

func (r *repository) write(ctx context.Context, next func(*sql.Tx) (*domain.Library, error)) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.writeMu.Lock()
	defer r.writeMu.Unlock()
	tx, derivedOK, err := r.beginWrite(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	lib, err := next(tx)
	if err != nil || lib == nil {
		return err
	}
	if err := saveLibraryTx(ctx, tx, lib, derivedOK); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := tx.Commit(); err != nil {
		return err
	}
	if !derivedOK {
		if err := r.rebuildDerived(ctx); err != nil {
			r.derivedNote = "Search index unavailable; using canonical scan."
		}
	}
	return nil
}

func (r *repository) beginWrite(ctx context.Context) (*sql.Tx, bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.check(); err != nil {
		return nil, false, err
	}
	if err := r.refreshInitializedLocked(ctx); err != nil {
		return nil, false, err
	}
	derivedOK, err := r.checkDerivedLocked(ctx)
	if err != nil {
		return nil, false, err
	}
	tx, err := r.db.BeginTx(ctx, nil)
	return tx, derivedOK, err
}

func saveLibraryTx(ctx context.Context, tx *sql.Tx, lib *domain.Library, derivedOK bool) error {
	stored, seqs, err := loadNoteStates(ctx, tx)
	if err != nil {
		return err
	}
	bookIDs := map[string]bool{}
	for _, book := range lib.Notebooks {
		bookIDs[book.ID] = true
	}
	if err := saveNotebooksTx(ctx, tx, lib.Notebooks); err != nil {
		return err
	}
	if err := saveTemplatesTx(ctx, tx, lib.Templates); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO library_meta(id,extra_json) VALUES(1,'{}')`); err != nil {
		return err
	}
	save := &noteSave{tx: tx, lib: lib, names: notebookNameMap(lib.Notebooks), bookIDs: bookIDs, derivedOK: derivedOK, stored: stored, seqs: seqs}
	if err := save.writeChangedNotes(ctx); err != nil {
		return err
	}
	if err := save.deleteMissingNotes(ctx); err != nil {
		return err
	}
	if err := saveActivityTx(ctx, tx, lib); err != nil {
		return err
	}
	if !derivedOK {
		return dropDerivedTx(ctx, tx)
	}
	return nil
}

func (r *repository) checkDerivedLocked(ctx context.Context) (bool, error) {
	derivedOK := true
	var marker int
	if err := r.db.QueryRowContext(ctx, `SELECT 1 FROM notes_fts LIMIT 1`).Scan(&marker); err != nil && err != sql.ErrNoRows {
		if rebuildErr := r.rebuildDerived(ctx); rebuildErr != nil {
			if err := ctx.Err(); err != nil {
				return false, err
			}
			derivedOK = false
			r.derivedNote = "Search index unavailable; using canonical scan."
		}
	}
	if err := r.db.QueryRowContext(ctx, `SELECT 1 FROM counts LIMIT 1`).Scan(&marker); err != nil && err != sql.ErrNoRows {
		if rebuildErr := r.rebuildDerived(ctx); rebuildErr != nil {
			if err := ctx.Err(); err != nil {
				return false, err
			}
			derivedOK = false
			r.derivedNote = "Search index and counts unavailable; using canonical scan."
		}
	}
	return derivedOK, nil
}

func dropDerivedTx(ctx context.Context, tx *sql.Tx) error {
	if _, err := tx.ExecContext(ctx, `DROP TABLE IF EXISTS notes_fts`); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `DELETE FROM counts`)
	return err
}
