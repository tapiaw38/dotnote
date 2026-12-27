package library

import (
	"context"
	"database/sql"
	"dotnote/internal/adapters/datasources/libraryformat"
	"dotnote/internal/domain"
	"encoding/json"
	"errors"
	"strings"

	_ "modernc.org/sqlite"
)

func validateChangedNote(note domain.Note, bookIDs map[string]bool) error {
	if strings.TrimSpace(note.ID) == "" {
		return errors.New("Invalid note")
	}
	if !note.Status.Valid() {
		return errors.New("Invalid note status")
	}
	if len(note.Revisions) > domain.RevisionLimit {
		return errors.New("Invalid note revision")
	}
	if note.NotebookID != nil && !bookIDs[*note.NotebookID] {
		return errors.New("Invalid note notebook")
	}
	for _, tag := range note.Tags {
		if strings.HasPrefix(tag, "__invalid__") {
			return errors.New("Invalid note tags")
		}
	}
	return nil
}

func (r *repository) save(ctx context.Context, lib *domain.Library) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.check(); err != nil {
		return err
	}
	if lib == nil {
		return errors.New("empty library")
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
	derivedOK := true
	var marker int
	if err := r.db.QueryRowContext(ctx, `SELECT 1 FROM notes_fts LIMIT 1`).Scan(&marker); err != nil && err != sql.ErrNoRows {
		if rebuildErr := r.rebuildDerived(ctx); rebuildErr != nil {
			if err := ctx.Err(); err != nil {
				return err
			}
			derivedOK = false
			r.derivedNote = "Search index unavailable; using canonical scan."
		}
	}
	if err := r.db.QueryRowContext(ctx, `SELECT 1 FROM counts LIMIT 1`).Scan(&marker); err != nil && err != sql.ErrNoRows {
		if rebuildErr := r.rebuildDerived(ctx); rebuildErr != nil {
			if err := ctx.Err(); err != nil {
				return err
			}
			derivedOK = false
			r.derivedNote = "Search index and counts unavailable; using canonical scan."
		}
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
	oldBookExtras := map[string]json.RawMessage{}
	bookRows, err := tx.QueryContext(ctx, `SELECT id, extra_json FROM notebooks`)
	if err != nil {
		return err
	}
	for bookRows.Next() {
		var id, extra string
		if err := bookRows.Scan(&id, &extra); err != nil {
			bookRows.Close()
			return err
		}
		oldBookExtras[id] = json.RawMessage(extra)
	}
	bookRows.Close()
	if _, err := tx.ExecContext(ctx, `DELETE FROM notebooks`); err != nil {
		return err
	}
	for i, book := range lib.Notebooks {
		extra := oldBookExtras[book.ID]
		if len(extra) == 0 {
			extra = json.RawMessage(`{}`)
		}
		rawDoc := mergeNotebookRaw(book, extra)
		if _, err := tx.ExecContext(ctx, `INSERT INTO notebooks(id,seq,name,name_fold,parent_id,icon,ord,extra_json,notebook_json) VALUES(?,?,?,?,?,?,?,?,?)`, book.ID, i, book.Name, fold(book.Name), book.ParentID, book.Icon, book.Order, string(extra), string(rawDoc)); err != nil {
			return err
		}
	}
	oldTemplateExtras := map[string]json.RawMessage{}
	tRow, err := tx.QueryContext(ctx, `SELECT id, extra_json FROM templates`)
	if err != nil {
		return err
	}
	for tRow.Next() {
		var id, extra string
		if err := tRow.Scan(&id, &extra); err != nil {
			tRow.Close()
			return err
		}
		oldTemplateExtras[id] = json.RawMessage(extra)
	}
	tRow.Close()
	if _, err := tx.ExecContext(ctx, `DELETE FROM templates`); err != nil {
		return err
	}
	for i, tmpl := range lib.Templates {
		extra := oldTemplateExtras[tmpl.ID]
		if len(extra) == 0 {
			extra = json.RawMessage(`{}`)
		}
		if err := insertTemplateTx(ctx, tx, tmpl, i, extra, mergeTemplateRaw(tmpl, extra)); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO library_meta(id,extra_json) VALUES(1,'{}')`); err != nil {
		return err
	}
	pendingState := map[string]noteState{}
	pendingSeq := map[string]float64{}
	var pendingDelete []string
	added := false
	usedSeq := func(id string) (float64, bool) {
		if seq, ok := pendingSeq[id]; ok {
			return seq, true
		}
		seq, ok := r.seqs[id]
		return seq, ok
	}
	nextSeqFor := func(index int) float64 {
		if index > 0 {
			if prevSeq, ok := usedSeq(lib.Notes[index-1].ID); ok {
				if index+1 < len(lib.Notes) {
					if nextSeq, ok2 := usedSeq(lib.Notes[index+1].ID); ok2 && nextSeq > prevSeq {
						return (prevSeq + nextSeq) / 2
					}
				}
				return prevSeq + 1
			}
		}
		if len(r.seqs) == 0 {
			return 1
		}
		minSeq := 0.0
		first := true
		for _, seq := range r.seqs {
			if first || seq < minSeq {
				minSeq = seq
				first = false
			}
		}
		return minSeq - 1
	}
	for i := range lib.Notes {
		note := &lib.Notes[i]
		nb := notebookNameOf(names, note.NotebookID)
		st, exists := r.states[note.ID]
		if exists && sameState(st, *note, nb) {
			continue
		}
		if err := validateChangedNote(*note, bookIDs); err != nil {
			return err
		}
		var seq float64
		if exists {
			if s, ok := r.seqs[note.ID]; ok {
				seq = s
			} else {
				seq = nextSeqFor(i)
			}
		} else {
			added = true
			seq = nextSeqFor(i)
		}
		var oldExtra json.RawMessage = json.RawMessage(`{}`)
		var oldRowID int64
		if exists {
			var extra string
			if err := tx.QueryRowContext(ctx, `SELECT extra_json FROM notes WHERE id = ?`, note.ID).Scan(&extra); err == nil {
				oldExtra = json.RawMessage(extra)
			}
			_ = tx.QueryRowContext(ctx, `SELECT rowid FROM notes WHERE id = ?`, note.ID).Scan(&oldRowID)
			if derivedOK {
				var status, notebook string
				var deleted sql.NullFloat64
				_ = tx.QueryRowContext(ctx, `SELECT status_raw, notebook_id, deleted_at FROM notes WHERE id = ?`, note.ID).Scan(&status, &notebook, &deleted)
				if !deleted.Valid {
					_ = adjustCount(ctx, tx, "status", status, -1)
					_ = adjustCount(ctx, tx, "notebook", notebook, -1)
					tagRows, _ := tx.QueryContext(ctx, `SELECT tag FROM tags WHERE note_id = ?`, note.ID)
					if tagRows != nil {
						for tagRows.Next() {
							var tag string
							if tagRows.Scan(&tag) == nil {
								_ = adjustCount(ctx, tx, "tag", tag, -1)
							}
						}
						tagRows.Close()
					}
				}
			}
			if _, err := tx.ExecContext(ctx, `DELETE FROM notes_fts WHERE rowid = ?`, oldRowID); err != nil && derivedOK {
				return err
			}
			if _, err := tx.ExecContext(ctx, `DELETE FROM notes WHERE id = ?`, note.ID); err != nil {
				return err
			}
		}
		rawDoc := mergeNoteRaw(*note, oldExtra)
		if err := insertNoteTx(ctx, tx, *note, seq, names, oldExtra, rawDoc); err != nil {
			return err
		}
		if derivedOK && note.DeletedAt == nil {
			_ = adjustCount(ctx, tx, "status", string(note.Status), 1)
			_ = adjustCount(ctx, tx, "notebook", notebookIDString(note.NotebookID), 1)
			for _, tag := range note.Tags {
				_ = adjustCount(ctx, tx, "tag", tag, 1)
			}
		}
		pendingState[note.ID] = stateOf(*note, nb)
		pendingSeq[note.ID] = seq
	}
	if added || len(lib.Notes) != len(r.states) {
		seen := make(map[string]struct{}, len(lib.Notes))
		for i := range lib.Notes {
			seen[lib.Notes[i].ID] = struct{}{}
		}
		for id := range r.states {
			if _, ok := seen[id]; ok {
				continue
			}
			if derivedOK {
				var status, notebook string
				var deleted sql.NullFloat64
				if err := tx.QueryRowContext(ctx, `SELECT status_raw, notebook_id, deleted_at FROM notes WHERE id = ?`, id).Scan(&status, &notebook, &deleted); err == nil && !deleted.Valid {
					_ = adjustCount(ctx, tx, "status", status, -1)
					_ = adjustCount(ctx, tx, "notebook", notebook, -1)
					tagRows, _ := tx.QueryContext(ctx, `SELECT tag FROM tags WHERE note_id = ?`, id)
					if tagRows != nil {
						for tagRows.Next() {
							var tag string
							if tagRows.Scan(&tag) == nil {
								_ = adjustCount(ctx, tx, "tag", tag, -1)
							}
						}
						tagRows.Close()
					}
				}
			}
			var rowID int64
			_ = tx.QueryRowContext(ctx, `SELECT rowid FROM notes WHERE id = ?`, id).Scan(&rowID)
			if _, err := tx.ExecContext(ctx, `DELETE FROM notes WHERE id = ?`, id); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, `DELETE FROM tags WHERE note_id = ?`, id); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, `DELETE FROM revisions WHERE note_id = ?`, id); err != nil {
				return err
			}
			if rowID != 0 {
				if _, err := tx.ExecContext(ctx, `DELETE FROM notes_fts WHERE rowid = ?`, rowID); err != nil && derivedOK {
					return err
				}
			}
			pendingDelete = append(pendingDelete, id)
		}
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM activity`); err != nil {
		return err
	}
	for day, activity := range lib.Activity {
		if _, err := tx.ExecContext(ctx, `INSERT INTO activity(day,created,edited) VALUES(?,?,?)`, day, activity.Created, activity.Edited); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM activity_dedupe`); err != nil {
		return err
	}
	if lib.ActivityDay != "" {
		for i, id := range lib.ActivityIDs {
			if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO activity_dedupe(day,note_id,position) VALUES(?,?,?)`, lib.ActivityDay, id, i); err != nil {
				return err
			}
		}
	}
	if !derivedOK {

		if _, err := tx.ExecContext(ctx, `DROP TABLE IF EXISTS notes_fts`); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM counts`); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	for id, st := range pendingState {
		r.states[id] = st
	}
	for id, seq := range pendingSeq {
		r.seqs[id] = seq
	}
	for _, id := range pendingDelete {
		delete(r.states, id)
		delete(r.seqs, id)
	}
	if !derivedOK {
		_ = r.rebuildDerived(ctx)
	}
	return nil
}
