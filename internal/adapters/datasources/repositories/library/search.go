package library

import (
	"context"
	"dotnote/internal/adapters/datasources/libraryformat"
	"dotnote/internal/domain"
	"dotnote/internal/platform/search"
	"strings"

	_ "modernc.org/sqlite"
)

func ftsQuote(value string) string {
	return `"` + strings.ReplaceAll(value, `"`, `""`) + `"`
}

func textCondition(field, value string, args *[]any) string {
	short := len([]rune(value)) < 3
	if field == "title" {
		if short {
			*args = append(*args, value)
			return `instr(notes.title_fold, ?) > 0`
		}
		*args = append(*args, `title : `+ftsQuote(value))
		return `notes.id IN (SELECT note_id FROM notes_fts WHERE notes_fts MATCH ?)`
	}
	if short {
		*args = append(*args, value, value)
		return `(instr(notes.title_fold, ?) > 0 OR instr(notes.body_fold, ?) > 0)`
	}
	*args = append(*args, ftsQuote(value))
	return `notes.id IN (SELECT note_id FROM notes_fts WHERE notes_fts MATCH ?)`
}

func termCondition(t search.Term, args *[]any) string {
	var cond string
	switch t.Field {
	case "tag":
		*args = append(*args, t.Value)
		cond = `EXISTS (SELECT 1 FROM tags WHERE tags.note_id = notes.id AND tags.tag_fold = ?)`
	case "status":
		*args = append(*args, t.Value)
		cond = `notes.status_fold = ?`
	case "book", "notebook":
		*args = append(*args, t.Value)
		cond = `notes.notebook_id IN (SELECT id FROM notebooks WHERE name_fold = ?)`
	case "title":
		cond = textCondition("title", t.Value, args)
	case "is":
		switch t.Value {
		case "pinned":
			cond = `notes.pinned = 1`
		case "unread":
			cond = `notes.agent_unread = 1`
		default:
			cond = `0 = 1`
		}
	default:
		text := textCondition("", t.Value, args)
		*args = append(*args, t.Value)
		cond = `(` + text + ` OR EXISTS (SELECT 1 FROM tags WHERE tags.note_id = notes.id AND instr(tags.tag_fold, ?) > 0))`
	}
	if t.Negative {
		return `NOT (` + cond + `)`
	}
	return `(` + cond + `)`
}

func (r *repository) searchSQL(ctx context.Context, options search.Options, useFTS bool) ([]domain.Note, error) {
	order := options.Order
	if order == "" {
		order = "updated-desc"
	}
	args := []any{}
	where := []string{`notes.deleted_at IS NULL`}
	if options.NotebookID != nil && *options.NotebookID != "" {
		args = append(args, *options.NotebookID)
		where = append(where, `notes.notebook_id IN (SELECT id FROM sub)`)
	}
	if options.Tag != "" {
		args = append(args, options.Tag)
		where = append(where, `EXISTS (SELECT 1 FROM tags WHERE tags.note_id = notes.id AND tags.tag = ?)`)
	}
	if options.Status != "" {
		args = append(args, options.Status)
		where = append(where, `notes.status_raw = ?`)
	}
	if options.PinnedOnly {
		where = append(where, `notes.pinned = 1`)
	}
	for _, term := range search.CompileQuery(options.Search) {
		if !useFTS && (term.Field == "" || term.Field == "title") {
			if term.Field == "title" {
				appendAny(&args, term.Value)
				where = append(where, `instr(notes.title_fold, ?) > 0`)
			} else {
				appendAny(&args, term.Value, term.Value, term.Value)
				where = append(where, `(instr(notes.title_fold, ?) > 0 OR instr(notes.body_fold, ?) > 0 OR EXISTS (SELECT 1 FROM tags WHERE tags.note_id = notes.id AND instr(tags.tag_fold, ?) > 0))`)
			}
			if term.Negative {
				where[len(where)-1] = `NOT (` + where[len(where)-1] + `)`
			}
			continue
		}
		where = append(where, termCondition(term, &args))
	}
	query := `SELECT notes.note_json FROM notes WHERE ` + strings.Join(where, " AND ")
	if options.NotebookID != nil && *options.NotebookID != "" {
		query = `WITH RECURSIVE sub(id) AS (SELECT ? UNION ALL SELECT n.id FROM notebooks n JOIN sub ON n.parent_id = sub.id) ` + query
	}
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	notes := []domain.Note{}
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		var note domain.Note
		if err := libraryformat.UnmarshalNote([]byte(raw), &note); err != nil {
			return nil, err
		}
		notes = append(notes, note)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	search.SortNotes(notes, order)
	return notes, nil
}

func appendAny(args *[]any, values ...any) *[]any {
	*args = append(*args, values...)
	return args
}

func (r *repository) canonicalScanSearch(ctx context.Context, options search.Options) ([]domain.Note, error) {
	lib := &domain.Library{Notebooks: []domain.Notebook{}, Notes: []domain.Note{}}
	bookRows, err := r.db.QueryContext(ctx, `SELECT notebook_json FROM notebooks ORDER BY seq, rowid`)
	if err != nil {
		return nil, err
	}
	for bookRows.Next() {
		var raw string
		if err := bookRows.Scan(&raw); err != nil {
			bookRows.Close()
			return nil, err
		}
		var book domain.Notebook
		if libraryformat.UnmarshalNotebook([]byte(raw), &book) == nil {
			lib.Notebooks = append(lib.Notebooks, book)
		}
	}
	bookRows.Close()
	noteRows, err := r.db.QueryContext(ctx, `SELECT note_json FROM notes ORDER BY seq, rowid`)
	if err != nil {
		return nil, err
	}
	for noteRows.Next() {
		var raw string
		if err := noteRows.Scan(&raw); err != nil {
			noteRows.Close()
			return nil, err
		}
		var note domain.Note
		if libraryformat.UnmarshalNote([]byte(raw), &note) == nil {
			lib.Notes = append(lib.Notes, note)
		}
	}
	noteRows.Close()
	return search.VisibleNotes(lib, options), nil
}

func (r *repository) ListNotes(ctx context.Context, filters ListNotesFilterOptions) ([]domain.Note, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	options := search.Options(filters)
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.check(); err != nil {
		return nil, err
	}
	if _, dirty := r.readMeta(ctx, "fts_dirty"); !dirty {
		if notes, err := r.searchSQL(ctx, options, true); err == nil {
			return notes, nil
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.derivedNote = "Search index unavailable; using canonical SQLite scan."
	notes, scanErr := r.canonicalScanSearch(ctx, options)
	if scanErr != nil {
		return nil, scanErr
	}
	return notes, nil
}
