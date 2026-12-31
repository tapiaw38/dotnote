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

func emptyCounts() Counts {
	return Counts{Status: map[string]int{}, Tags: map[string]int{}, Notebooks: map[string]int{}}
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
	out := emptyCounts()
	err := eachRow(ctx, r.db, func(rows *sql.Rows) error {
		var kind, key string
		var value int
		if err := rows.Scan(&kind, &key, &value); err != nil {
			return err
		}
		switch kind {
		case "status":
			out.Status[key] = value
		case "tag":
			out.Tags[key] = value
		case "notebook":
			out.Notebooks[key] = value
		}
		return nil
	}, `SELECT kind, key, value FROM counts`)
	if err == nil && len(out.Status)+len(out.Tags)+len(out.Notebooks) > 0 {
		return out, nil
	}
	out = emptyCounts()

	type nrow struct {
		id, status string
		notebook   sql.NullString
	}
	activeRows := []nrow{}
	err = eachRow(ctx, r.db, func(rows *sql.Rows) error {
		var id, status string
		var notebook sql.NullString
		var deleted sql.NullFloat64
		if err := rows.Scan(&id, &status, &notebook, &deleted); err != nil {
			return err
		}
		if !deleted.Valid {
			activeRows = append(activeRows, nrow{id: id, status: status, notebook: notebook})
		}
		return nil
	}, `SELECT id, status_raw, notebook_id, deleted_at FROM notes`)
	if err != nil {
		return out, err
	}
	for _, row := range activeRows {
		out.Status[row.status]++
		if row.notebook.Valid {
			out.Notebooks[row.notebook.String]++
		} else {
			out.Notebooks[""]++
		}
		err := eachRow(ctx, r.db, func(rows *sql.Rows) error {
			var tag string
			if err := rows.Scan(&tag); err != nil {
				return err
			}
			out.Tags[tag]++
			return nil
		}, `SELECT tag FROM tags WHERE note_id = ?`, row.id)
		if err != nil {
			return out, err
		}
	}
	if !r.writeMu.TryLock() {
		return out, nil
	}
	defer r.writeMu.Unlock()
	if err := r.rebuildDerivedCountsOnly(ctx); err == nil {
		r.derivedNote = ""
	}
	return out, nil
}
