package library

import (
	"context"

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
	if !r.initialized {
		has, err := r.hasCanonicalData(ctx)
		if err != nil {
			return nil, err
		}
		r.initialized = has
	}
	lib := &domain.Library{Notebooks: []domain.Notebook{}, Notes: []domain.Note{}, Templates: []domain.Template{}}
	rows, err := r.db.QueryContext(ctx, `SELECT notebook_json FROM notebooks ORDER BY seq, rowid`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			rows.Close()
			return nil, err
		}
		var book domain.Notebook
		if err := libraryformat.UnmarshalNotebook([]byte(raw), &book); err != nil {
			rows.Close()
			return nil, err
		}
		lib.Notebooks = append(lib.Notebooks, book)
	}
	rows.Close()
	rows, err = r.db.QueryContext(ctx, `SELECT note_json FROM notes ORDER BY seq, rowid`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			rows.Close()
			return nil, err
		}
		var note domain.Note
		if err := libraryformat.UnmarshalNote([]byte(raw), &note); err != nil {
			rows.Close()
			return nil, err
		}
		lib.Notes = append(lib.Notes, note)
	}
	rows.Close()
	rows, err = r.db.QueryContext(ctx, `SELECT template_json FROM templates ORDER BY seq, rowid`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			rows.Close()
			return nil, err
		}
		var tmpl domain.Template
		if err := libraryformat.UnmarshalTemplate([]byte(raw), &tmpl); err != nil {
			rows.Close()
			return nil, err
		}
		lib.Templates = append(lib.Templates, tmpl)
	}
	rows.Close()
	if len(lib.Templates) == 0 {
		lib.Templates = nil
	}
	activity := map[string]domain.DayActivity{}
	rows, err = r.db.QueryContext(ctx, `SELECT day, created, edited FROM activity`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var day string
		var created, edited int
		if err := rows.Scan(&day, &created, &edited); err != nil {
			rows.Close()
			return nil, err
		}
		activity[day] = domain.DayActivity{Created: created, Edited: edited}
	}
	rows.Close()
	if len(activity) > 0 {
		lib.Activity = activity
	}
	dedupeDay := ""
	var dedupeIDs []string
	rows, err = r.db.QueryContext(ctx, `SELECT day, note_id FROM activity_dedupe ORDER BY day DESC, position, note_id`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var day, id string
		if err := rows.Scan(&day, &id); err != nil {
			rows.Close()
			return nil, err
		}
		if dedupeDay == "" {
			dedupeDay = day
		}
		if day == dedupeDay {
			dedupeIDs = append(dedupeIDs, id)
		}
	}
	rows.Close()
	if dedupeDay != "" {
		lib.ActivityDay = dedupeDay
		lib.ActivityIDs = dedupeIDs
	}
	return lib, nil
}
