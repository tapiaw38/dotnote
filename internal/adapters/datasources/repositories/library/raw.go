package library

import (
	"context"
	"database/sql"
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
	return r.loadStateCachesLocked(ctx)
}

func (r *repository) libraryExtraQ(ctx context.Context, q queryer) map[string]json.RawMessage {
	extra := map[string]json.RawMessage{}
	var raw string
	if err := q.QueryRowContext(ctx, `SELECT extra_json FROM library_meta WHERE id = 1`).Scan(&raw); err == nil {
		_ = json.Unmarshal([]byte(raw), &extra)
	}
	return extra
}

func exportRawQ(ctx context.Context, q queryer) ([]byte, error) {
	root := map[string]any{}
	extra := map[string]json.RawMessage{}
	var raw string
	if err := q.QueryRowContext(ctx, `SELECT extra_json FROM library_meta WHERE id = 1`).Scan(&raw); err == nil {
		_ = json.Unmarshal([]byte(raw), &extra)
	}
	for key, value := range extra {
		var v any
		if json.Unmarshal(value, &v) == nil {
			root[key] = v
		}
	}
	notebooks := []any{}
	err := eachRow(ctx, q, func(rows *sql.Rows) error {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			return err
		}
		var obj any
		if json.Unmarshal([]byte(raw), &obj) == nil {
			notebooks = append(notebooks, obj)
		}
		return nil
	}, `SELECT notebook_json FROM notebooks ORDER BY seq, rowid`)
	if err != nil {
		return nil, err
	}
	root["notebooks"] = notebooks
	notes := []any{}
	err = eachRow(ctx, q, func(rows *sql.Rows) error {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			return err
		}
		var obj any
		if json.Unmarshal([]byte(raw), &obj) == nil {
			notes = append(notes, obj)
		}
		return nil
	}, `SELECT note_json FROM notes ORDER BY seq, rowid`)
	if err != nil {
		return nil, err
	}
	root["notes"] = notes
	templates := []any{}
	hasTemplates := false
	var presence string
	if err := q.QueryRowContext(ctx, `SELECT value FROM meta WHERE key='templates_present'`).Scan(&presence); err == nil && presence == "true" {
		hasTemplates = true
	}
	err = eachRow(ctx, q, func(rows *sql.Rows) error {
		hasTemplates = true
		var raw string
		if err := rows.Scan(&raw); err != nil {
			return err
		}
		var obj any
		if json.Unmarshal([]byte(raw), &obj) == nil {
			templates = append(templates, obj)
		}
		return nil
	}, `SELECT template_json FROM templates ORDER BY seq, rowid`)
	if err != nil {
		return nil, err
	}
	if hasTemplates {
		root["templates"] = templates
	}
	activity := map[string]any{}
	err = eachRow(ctx, q, func(rows *sql.Rows) error {
		var day string
		var created, edited int
		if err := rows.Scan(&day, &created, &edited); err != nil {
			return err
		}
		activity[day] = map[string]int{"created": created, "edited": edited}
		return nil
	}, `SELECT day, created, edited FROM activity`)
	if err != nil {
		return nil, err
	}
	if len(activity) > 0 {
		root["activity"] = activity
	}
	dedupeDay := ""
	var dedupeIDs []string
	err = eachRow(ctx, q, func(rows *sql.Rows) error {
		var day, id string
		if err := rows.Scan(&day, &id); err != nil {
			return err
		}
		if dedupeDay == "" {
			dedupeDay = day
		}
		if day == dedupeDay {
			dedupeIDs = append(dedupeIDs, id)
		}
		return nil
	}, `SELECT day, note_id FROM activity_dedupe ORDER BY day DESC, position, note_id`)
	if err != nil {
		return nil, err
	}
	if dedupeDay != "" {
		root["activityDay"] = dedupeDay
		root["activityIds"] = dedupeIDs
	}
	out, err := json.Marshal(root)
	if err != nil {
		return nil, err
	}
	return out, nil
}
