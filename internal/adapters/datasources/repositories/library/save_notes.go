package library

import (
	"context"
	"database/sql"
	"dotnote/internal/domain"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"encoding/json"
	"errors"
	"strings"
)

type noteSave struct {
	tx        *sql.Tx
	lib       *domain.Library
	names     map[string]string
	bookIDs   map[string]bool
	derivedOK bool
	states    map[string]noteState
	seqs      map[string]float64
	deleted   []string
	removed   []string
	stored    map[string]struct{}
}

func validateChangedNote(note domain.Note, bookIDs map[string]bool) error {
	if strings.TrimSpace(note.ID) == "" {
		return apperrors.NewApplicationError(mappings.LibraryNoteIDInvalidError, nil)
	}
	if !note.Status.Valid() {
		return apperrors.NewApplicationError(mappings.NoteStatusInvalidError, nil)
	}
	if len(note.Revisions) > domain.RevisionLimit {
		return apperrors.NewApplicationError(mappings.LibraryNoteRevisionInvalidError, nil)
	}
	if note.NotebookID != nil && !bookIDs[*note.NotebookID] {
		return apperrors.NewApplicationError(mappings.LibraryNoteNotebookInvalidError, nil)
	}
	for _, tag := range note.Tags {
		if strings.HasPrefix(tag, "__invalid__") {
			return apperrors.NewApplicationError(mappings.LibraryNoteTagsInvalidError, nil)
		}
	}
	return nil
}

func readIfPresent(row *sql.Row, values ...any) (bool, error) {
	err := row.Scan(values...)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func uncountNote(ctx context.Context, tx *sql.Tx, id string) error {
	var status string
	var notebook sql.NullString
	var deleted sql.NullFloat64
	found, err := readIfPresent(tx.QueryRowContext(ctx, `SELECT status_raw, notebook_id, deleted_at FROM notes WHERE id = ?`, id), &status, &notebook, &deleted)
	if err != nil || !found || deleted.Valid {
		return err
	}
	_ = adjustCount(ctx, tx, "status", status, -1)
	_ = adjustCount(ctx, tx, "notebook", notebook.String, -1)
	return eachRow(ctx, tx, func(rows *sql.Rows) error {
		var tag string
		if err := rows.Scan(&tag); err != nil {
			return err
		}
		_ = adjustCount(ctx, tx, "tag", tag, -1)
		return nil
	}, `SELECT tag FROM tags WHERE note_id = ?`, id)
}

func (r *repository) usedSeqLocked(save *noteSave, id string) (float64, bool) {
	if seq, ok := save.seqs[id]; ok {
		return seq, true
	}
	seq, ok := r.seqs[id]
	return seq, ok
}

func (r *repository) nextSeqLocked(save *noteSave, index int) float64 {
	if index > 0 {
		if prevSeq, ok := r.usedSeqLocked(save, save.lib.Notes[index-1].ID); ok {
			if index+1 < len(save.lib.Notes) {
				if nextSeq, ok2 := r.usedSeqLocked(save, save.lib.Notes[index+1].ID); ok2 && nextSeq > prevSeq {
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

func (r *repository) saveNotesLocked(ctx context.Context, save *noteSave) error {
	for i := range save.lib.Notes {
		note := &save.lib.Notes[i]
		nb := notebookNameOf(save.names, note.NotebookID)
		st, cached := r.states[note.ID]
		if cached && sameState(st, *note, nb) {
			continue
		}
		if err := validateChangedNote(*note, save.bookIDs); err != nil {
			return err
		}
		seq, exists, err := r.seqForSaveLocked(ctx, save, i, cached)
		if err != nil {
			return err
		}
		oldExtra := json.RawMessage(`{}`)
		if exists {
			if oldExtra, err = removeChangedNoteTx(ctx, save.tx, note.ID, save.derivedOK); err != nil {
				return err
			}
		}
		if err := writeNoteTx(ctx, save, *note, seq, oldExtra); err != nil {
			return err
		}
		save.states[note.ID] = stateOf(*note, nb)
		save.seqs[note.ID] = seq
	}
	return nil
}

func removeChangedNoteTx(ctx context.Context, tx *sql.Tx, id string, derivedOK bool) (json.RawMessage, error) {
	oldExtra := json.RawMessage(`{}`)
	var oldRowID int64
	var extra string
	found, err := readIfPresent(tx.QueryRowContext(ctx, `SELECT extra_json FROM notes WHERE id = ?`, id), &extra)
	if err != nil {
		return nil, err
	}
	if found {
		oldExtra = json.RawMessage(extra)
	}
	if _, err := readIfPresent(tx.QueryRowContext(ctx, `SELECT rowid FROM notes WHERE id = ?`, id), &oldRowID); err != nil {
		return nil, err
	}
	if derivedOK {
		if err := uncountNote(ctx, tx, id); err != nil {
			return nil, err
		}
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM notes_fts WHERE rowid = ?`, oldRowID); err != nil && derivedOK {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM notes WHERE id = ?`, id); err != nil {
		return nil, err
	}
	return oldExtra, nil
}

func writeNoteTx(ctx context.Context, save *noteSave, note domain.Note, seq float64, oldExtra json.RawMessage) error {
	rawDoc := mergeNoteRaw(note, oldExtra)
	if err := insertNoteTx(ctx, save.tx, note, seq, save.names, oldExtra, rawDoc); err != nil {
		return err
	}
	if save.derivedOK && note.DeletedAt == nil {
		_ = adjustCount(ctx, save.tx, "status", string(note.Status), 1)
		_ = adjustCount(ctx, save.tx, "notebook", notebookIDString(note.NotebookID), 1)
		for _, tag := range note.Tags {
			_ = adjustCount(ctx, save.tx, "tag", tag, 1)
		}
	}
	return nil
}
