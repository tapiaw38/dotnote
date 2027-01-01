package library

import (
	"context"
	"dotnote/internal/domain"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"encoding/json"

	_ "modernc.org/sqlite"
)

func (r *repository) Initialize(ctx context.Context, lib *domain.Library) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.writeMu.Lock()
	defer r.writeMu.Unlock()
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.check(); err != nil {
		return err
	}
	if lib == nil {
		return apperrors.NewApplicationError(mappings.LibraryEmptyInvalidError, nil)
	}
	if r.initialized {
		return nil
	}
	has, err := r.hasCanonicalData(ctx)
	if err != nil {
		return err
	}
	if has {
		r.initialized = true
		return nil
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `INSERT OR REPLACE INTO library_meta(id,extra_json) VALUES(1,'{}')`); err != nil {
		return err
	}
	parsed := rawLibrary{lib: *lib, extras: rawExtras{library: map[string]json.RawMessage{}, notes: map[string]json.RawMessage{}, notebooks: map[string]json.RawMessage{}, templates: map[string]json.RawMessage{}}, noteJSON: map[string]json.RawMessage{}, bookJSON: map[string]json.RawMessage{}, tmplJSON: map[string]json.RawMessage{}}
	if err := importLibraryTx(ctx, tx, lib, parsed); err != nil {
		return err
	}
	if err := rebuildDerivedTx(ctx, tx); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT OR REPLACE INTO meta(key,value) VALUES('schema_version',?),('initialized','true')`, SchemaVersion); err != nil {
		return err
	}
	if err := writeStarterIDsTx(ctx, tx, lib); err != nil {
		return err
	}
	if parsed.hasTemplates {
		if _, err := tx.ExecContext(ctx, `INSERT OR REPLACE INTO meta(key,value) VALUES('templates_present','true')`); err != nil {
			return err
		}
	} else if _, err := tx.ExecContext(ctx, `DELETE FROM meta WHERE key='templates_present'`); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	r.derivedNote = ""
	r.initialized = true
	return r.checkStoredNotesLocked(ctx)
}
