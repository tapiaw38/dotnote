package library

import (
	"context"
	"dotnote/internal/adapters/datasources/libraryformat"
	"encoding/json"

	_ "modernc.org/sqlite"
)

func (r *repository) ReadRaw(ctx context.Context) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.check(); err != nil {
		return nil, err
	}
	data, err := exportRawQ(ctx, r.db)
	if err != nil {
		return nil, err
	}
	if err := libraryformat.ValidateJSON(data); err != nil {
		return nil, err
	}
	return data, nil
}

func (r *repository) WriteRaw(ctx context.Context, data []byte) error {
	parsed, err := parseRawLibrary(data)
	if err != nil {
		return err
	}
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
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, table := range []string{"notes", "notebooks", "tags", "revisions", "templates", "activity", "activity_dedupe", "notes_fts", "counts", "library_meta"} {
		if _, err := tx.ExecContext(ctx, `DELETE FROM `+table); err != nil {
			return err
		}
	}
	if err := importLibraryTx(ctx, tx, &parsed.lib, parsed); err != nil {
		return err
	}
	if err := rebuildDerivedTx(ctx, tx); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT OR REPLACE INTO meta(key,value) VALUES('schema_version',?),('initialized','true')`, SchemaVersion); err != nil {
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
	r.initialized = true
	r.derivedNote = ""
	return r.checkStoredNotesLocked(ctx)
}

func (r *repository) libraryExtraQ(ctx context.Context, q queryer) map[string]json.RawMessage {
	extra := map[string]json.RawMessage{}
	var raw string
	if err := q.QueryRowContext(ctx, `SELECT extra_json FROM library_meta WHERE id = 1`).Scan(&raw); err == nil {
		_ = json.Unmarshal([]byte(raw), &extra)
	}
	return extra
}
