package library

import (
	"context"
	"database/sql"
	"dotnote/internal/adapters/datasources/libraryformat"
	"dotnote/internal/domain"
	"encoding/json"
	"errors"
	"time"

	_ "modernc.org/sqlite"
)

func (r *repository) UpdateNoteText(ctx context.Context, id string, now time.Time, change func(*domain.Note) error) error {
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
	var rowID int64
	var raw, extra, bookName string
	err = tx.QueryRowContext(ctx, `SELECT n.rowid,n.note_json,n.extra_json,COALESCE(b.name,'') FROM notes n LEFT JOIN notebooks b ON b.id=n.notebook_id WHERE n.id=?`, id).Scan(&rowID, &raw, &extra, &bookName)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNoteNotFound
	}
	if err != nil {
		return err
	}
	var note domain.Note
	if err := libraryformat.UnmarshalNote([]byte(raw), &note); err != nil {
		return err
	}
	if err := recordTextActivity(ctx, tx, id, now); err != nil {
		return err
	}
	if err := change(&note); err != nil {
		return err
	}
	if err := validateChangedNote(note, map[string]bool{notebookIDString(note.NotebookID): true}); err != nil {
		return err
	}
	state := stateOf(note, bookName)
	titleFold, bodyFold := fold(note.Title), fold(note.Body)
	if _, err := tx.ExecContext(ctx, `UPDATE notes SET title=?,body=?,title_fold=?,body_fold=?,title_len=?,body_len=?,updated_at=?,note_json=?,rev_count=?,rev_sig=? WHERE id=?`, note.Title, note.Body, titleFold, bodyFold, len(note.Title), len(note.Body), note.UpdatedAt, string(mergeNoteRaw(note, json.RawMessage(extra))), state.revCount, state.revSig, id); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM revisions WHERE note_id=?`, id); err != nil {
		return err
	}
	for i, rev := range note.Revisions {
		if _, err := tx.ExecContext(ctx, `INSERT INTO revisions(note_id,idx,title,body,updated_at,saved_at) VALUES(?,?,?,?,?,?)`, id, i, rev.Title, rev.Body, rev.UpdatedAt, rev.SavedAt); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `INSERT OR REPLACE INTO notes_fts(rowid,note_id,title,body) VALUES(?,?,?,?)`, rowID, id, titleFold, bodyFold); err != nil {
		if _, err := tx.ExecContext(ctx, `SAVEPOINT repair_fts`); err != nil {
			return err
		}
		if err := rebuildDerivedTx(ctx, tx); err != nil {
			if _, err := tx.ExecContext(ctx, `ROLLBACK TO repair_fts`); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, `INSERT OR REPLACE INTO meta(key,value) VALUES('fts_dirty','true')`); err != nil {
				return err
			}
		} else if _, err := tx.ExecContext(ctx, `DELETE FROM meta WHERE key='fts_dirty'`); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `RELEASE repair_fts`); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	r.states[id] = state
	r.activitySig, r.dedupeSig = "", ""
	return nil
}

func recordTextActivity(ctx context.Context, tx *sql.Tx, id string, now time.Time) error {
	day := now.In(time.Local).Format(time.DateOnly)
	cutoff := now.In(time.Local).AddDate(0, 0, -399).Format(time.DateOnly)
	var exists int
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM activity)`).Scan(&exists); err != nil {
		return err
	}
	if exists == 0 {
		if _, err := tx.ExecContext(ctx, `INSERT INTO activity(day,created,edited)
			SELECT day,SUM(created),SUM(edited) FROM (
			 SELECT date(created_at / 1000, 'unixepoch','localtime') AS day,1 AS created,0 AS edited FROM notes WHERE created_at > 0
			 UNION ALL SELECT day,0,1 FROM (SELECT DISTINCT note_id,date(COALESCE(NULLIF(saved_at,0),updated_at) / 1000,'unixepoch','localtime') AS day FROM revisions)
			) WHERE day >= ? GROUP BY day`, cutoff); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM activity_dedupe WHERE day<>?`, day); err != nil {
		return err
	}
	result, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO activity_dedupe(day,note_id,position) VALUES(?,?,COALESCE((SELECT MAX(position)+1 FROM activity_dedupe WHERE day=?),0))`, day, id, day)
	if err != nil {
		return err
	}
	added, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if added != 0 {
		if _, err := tx.ExecContext(ctx, `INSERT INTO activity(day,edited) VALUES(?,1) ON CONFLICT(day) DO UPDATE SET edited=edited+1`, day); err != nil {
			return err
		}
	}
	_, err = tx.ExecContext(ctx, `DELETE FROM activity WHERE day<?`, cutoff)
	return err
}
