package library

import (
	"context"
	"database/sql"

	_ "modernc.org/sqlite"
)

type Counts struct {
	Status    map[string]int
	Tags      map[string]int
	Notebooks map[string]int
}

func (r *repository) Counts(ctx context.Context) (Counts, error) {
	if err := ctx.Err(); err != nil {
		return Counts{}, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.check(); err != nil {
		return Counts{}, err
	}
	out := Counts{Status: map[string]int{}, Tags: map[string]int{}, Notebooks: map[string]int{}}
	rows, err := r.db.QueryContext(ctx, `SELECT kind, key, value FROM counts`)
	if err == nil {
		for rows.Next() {
			var kind, key string
			var value int
			if err := rows.Scan(&kind, &key, &value); err != nil {
				rows.Close()
				return out, err
			}
			switch kind {
			case "status":
				out.Status[key] = value
			case "tag":
				out.Tags[key] = value
			case "notebook":
				out.Notebooks[key] = value
			}
		}
		rows.Close()
		if len(out.Status)+len(out.Tags)+len(out.Notebooks) > 0 {
			return out, nil
		}
	}

	noteRows, err := r.db.QueryContext(ctx, `SELECT id, status_raw, notebook_id, deleted_at FROM notes`)
	if err != nil {
		return out, err
	}
	type nrow struct {
		id, status string
		notebook   sql.NullString
	}
	activeRows := []nrow{}
	for noteRows.Next() {
		var id, status string
		var notebook sql.NullString
		var deleted sql.NullFloat64
		if err := noteRows.Scan(&id, &status, &notebook, &deleted); err != nil {
			noteRows.Close()
			return out, err
		}
		if !deleted.Valid {
			activeRows = append(activeRows, nrow{id: id, status: status, notebook: notebook})
		}
	}
	noteRows.Close()
	for _, row := range activeRows {
		out.Status[row.status]++
		if row.notebook.Valid {
			out.Notebooks[row.notebook.String]++
		} else {
			out.Notebooks[""]++
		}
		tagRows, err := r.db.QueryContext(ctx, `SELECT tag FROM tags WHERE note_id = ?`, row.id)
		if err != nil {
			return out, err
		}
		for tagRows.Next() {
			var tag string
			if tagRows.Scan(&tag) == nil {
				out.Tags[tag]++
			}
		}
		tagRows.Close()
	}
	if err := r.rebuildDerivedCountsOnly(ctx); err == nil {
		r.derivedNote = ""
	}
	return out, nil
}
