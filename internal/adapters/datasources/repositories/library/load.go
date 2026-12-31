package library

import (
	"context"
	"database/sql"

	"dotnote/internal/adapters/datasources/libraryformat"
	"dotnote/internal/domain"

	_ "modernc.org/sqlite"
)

func (r *repository) GetLibrary(ctx context.Context) (*domain.Library, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.check(); err != nil {
		return nil, err
	}
	if err := r.refreshInitializedLocked(ctx); err != nil {
		return nil, err
	}
	return readLibrary(ctx, r.db)
}

func (r *repository) refreshInitializedLocked(ctx context.Context) error {
	if r.initialized {
		return nil
	}
	has, err := r.hasCanonicalData(ctx)
	if err != nil {
		return err
	}
	r.initialized = has
	return nil
}

func readLibrary(ctx context.Context, q queryer) (*domain.Library, error) {
	lib := &domain.Library{Notebooks: []domain.Notebook{}, Notes: []domain.Note{}, Templates: []domain.Template{}}
	err := eachRow(ctx, q, func(rows *sql.Rows) error {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			return err
		}
		var book domain.Notebook
		if err := libraryformat.UnmarshalNotebook([]byte(raw), &book); err != nil {
			return err
		}
		lib.Notebooks = append(lib.Notebooks, book)
		return nil
	}, `SELECT notebook_json FROM notebooks ORDER BY seq, rowid`)
	if err != nil {
		return nil, err
	}
	err = eachRow(ctx, q, func(rows *sql.Rows) error {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			return err
		}
		var note domain.Note
		if err := libraryformat.UnmarshalNote([]byte(raw), &note); err != nil {
			return err
		}
		lib.Notes = append(lib.Notes, note)
		return nil
	}, `SELECT note_json FROM notes ORDER BY seq, rowid`)
	if err != nil {
		return nil, err
	}
	err = eachRow(ctx, q, func(rows *sql.Rows) error {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			return err
		}
		var tmpl domain.Template
		if err := libraryformat.UnmarshalTemplate([]byte(raw), &tmpl); err != nil {
			return err
		}
		lib.Templates = append(lib.Templates, tmpl)
		return nil
	}, `SELECT template_json FROM templates ORDER BY seq, rowid`)
	if err != nil {
		return nil, err
	}
	if len(lib.Templates) == 0 {
		lib.Templates = nil
	}
	activity := map[string]domain.DayActivity{}
	err = eachRow(ctx, q, func(rows *sql.Rows) error {
		var day string
		var created, edited int
		if err := rows.Scan(&day, &created, &edited); err != nil {
			return err
		}
		activity[day] = domain.DayActivity{Created: created, Edited: edited}
		return nil
	}, `SELECT day, created, edited FROM activity`)
	if err != nil {
		return nil, err
	}
	if len(activity) > 0 {
		lib.Activity = activity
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
		lib.ActivityDay = dedupeDay
		lib.ActivityIDs = dedupeIDs
	}
	return lib, nil
}
