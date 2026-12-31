package library

import (
	"context"
	"database/sql"
	"dotnote/internal/adapters/datasources/libraryformat"
	"dotnote/internal/domain"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"

	_ "modernc.org/sqlite"
)

func (r *repository) saveChanges(ctx context.Context, lib *domain.Library, stored map[string]struct{}) error {
	return r.save(ctx, lib, &noteSave{removed: removedNoteIDs(stored, lib.Notes), stored: stored})
}

func (r *repository) save(ctx context.Context, lib *domain.Library, save *noteSave) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.check(); err != nil {
		return err
	}
	if lib == nil {
		return apperrors.NewApplicationError(mappings.LibraryEmptyInvalidError, nil)
	}
	if len(lib.Notes) <= 5000 {
		encoded, err := libraryformat.MarshalLibrary(lib)
		if err != nil {
			return err
		}
		if err := libraryformat.ValidateJSON(encoded); err != nil {
			return err
		}
	}
	derivedOK, err := r.checkDerivedLocked(ctx)
	if err != nil {
		return err
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	names := notebookNameMap(lib.Notebooks)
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
	if save == nil {
		save = &noteSave{}
	}
	save.tx, save.lib, save.names, save.bookIDs, save.derivedOK = tx, lib, names, bookIDs, derivedOK
	save.states, save.seqs = map[string]noteState{}, map[string]float64{}
	r.forgetNotesDeletedElsewhereLocked(save)
	if err := r.saveNotesLocked(ctx, save); err != nil {
		return err
	}
	if err := r.deleteMissingNotesLocked(ctx, save); err != nil {
		return err
	}
	if err := saveActivityTx(ctx, tx, lib); err != nil {
		return err
	}
	if !derivedOK {
		if err := dropDerivedTx(ctx, tx); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	r.applySavedLocked(save)
	if !derivedOK {
		if err := r.rebuildDerived(ctx); err != nil {
			r.derivedNote = "Search index unavailable; using canonical scan."
		}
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

func (r *repository) applySavedLocked(save *noteSave) {
	for id, st := range save.states {
		r.states[id] = st
	}
	for id, seq := range save.seqs {
		r.seqs[id] = seq
	}
	for _, id := range save.deleted {
		delete(r.states, id)
		delete(r.seqs, id)
	}
}

func (r *repository) forgetNotesDeletedElsewhereLocked(save *noteSave) {
	if save.stored == nil {
		return
	}
	for id := range r.states {
		if _, stored := save.stored[id]; !stored {
			delete(r.states, id)
			delete(r.seqs, id)
		}
	}
}
