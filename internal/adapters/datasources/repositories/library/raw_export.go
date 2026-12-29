package library

import (
	"context"
	"database/sql"
	"encoding/json"
)

type rawExport func(context.Context, queryer, map[string]any) error

func exportRawQ(ctx context.Context, q queryer) ([]byte, error) {
	root := map[string]any{}
	exportLibraryExtraQ(ctx, q, root)
	for _, export := range []rawExport{exportNotebooksQ, exportNotesQ, exportTemplatesQ, exportActivityQ, exportActivityDedupeQ} {
		if err := export(ctx, q, root); err != nil {
			return nil, err
		}
	}
	out, err := json.Marshal(root)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func exportLibraryExtraQ(ctx context.Context, q queryer, root map[string]any) {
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
}

func exportDocumentsQ(ctx context.Context, q queryer, query string) ([]any, bool, error) {
	documents := []any{}
	found := false
	err := eachRow(ctx, q, func(rows *sql.Rows) error {
		found = true
		var raw string
		if err := rows.Scan(&raw); err != nil {
			return err
		}
		var obj any
		if json.Unmarshal([]byte(raw), &obj) == nil {
			documents = append(documents, obj)
		}
		return nil
	}, query)
	return documents, found, err
}

func exportNotebooksQ(ctx context.Context, q queryer, root map[string]any) error {
	notebooks, _, err := exportDocumentsQ(ctx, q, `SELECT notebook_json FROM notebooks ORDER BY seq, rowid`)
	if err != nil {
		return err
	}
	root["notebooks"] = notebooks
	return nil
}

func exportNotesQ(ctx context.Context, q queryer, root map[string]any) error {
	notes, _, err := exportDocumentsQ(ctx, q, `SELECT note_json FROM notes ORDER BY seq, rowid`)
	if err != nil {
		return err
	}
	root["notes"] = notes
	return nil
}

func exportTemplatesQ(ctx context.Context, q queryer, root map[string]any) error {
	hasTemplates := false
	var presence string
	if err := q.QueryRowContext(ctx, `SELECT value FROM meta WHERE key='templates_present'`).Scan(&presence); err == nil && presence == "true" {
		hasTemplates = true
	}
	templates, found, err := exportDocumentsQ(ctx, q, `SELECT template_json FROM templates ORDER BY seq, rowid`)
	if err != nil {
		return err
	}
	if hasTemplates || found {
		root["templates"] = templates
	}
	return nil
}

func exportActivityQ(ctx context.Context, q queryer, root map[string]any) error {
	activity := map[string]any{}
	err := eachRow(ctx, q, func(rows *sql.Rows) error {
		var day string
		var created, edited int
		if err := rows.Scan(&day, &created, &edited); err != nil {
			return err
		}
		activity[day] = map[string]int{"created": created, "edited": edited}
		return nil
	}, `SELECT day, created, edited FROM activity`)
	if err != nil {
		return err
	}
	if len(activity) > 0 {
		root["activity"] = activity
	}
	return nil
}

func exportActivityDedupeQ(ctx context.Context, q queryer, root map[string]any) error {
	dedupeDay := ""
	var dedupeIDs []string
	err := eachRow(ctx, q, func(rows *sql.Rows) error {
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
		return err
	}
	if dedupeDay != "" {
		root["activityDay"] = dedupeDay
		root["activityIds"] = dedupeIDs
	}
	return nil
}
