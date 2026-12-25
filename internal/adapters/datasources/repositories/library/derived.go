package library

import (
	"context"
	"database/sql"

	_ "modernc.org/sqlite"
)

func adjustCount(ctx context.Context, tx *sql.Tx, kind, key string, delta int) error {
	if key == "" || delta == 0 {
		return nil
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO counts(kind,key,value) VALUES(?,?,?) ON CONFLICT(kind,key) DO UPDATE SET value = value + excluded.value`, kind, key, delta); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `DELETE FROM counts WHERE kind = ? AND key = ? AND value <= 0`, kind, key)
	return err
}

func rebuildCountsTx(ctx context.Context, tx *sql.Tx) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM counts`); err != nil {
		return err
	}
	rows, err := tx.QueryContext(ctx, `SELECT id, status_raw, notebook_id, deleted_at FROM notes`)
	if err != nil {
		return err
	}
	type noteInfo struct {
		status   string
		notebook string
		deleted  bool
	}
	infos := map[string]noteInfo{}
	for rows.Next() {
		var id, status string
		var notebook sql.NullString
		var deleted sql.NullFloat64
		if err := rows.Scan(&id, &status, &notebook, &deleted); err != nil {
			rows.Close()
			return err
		}
		infos[id] = noteInfo{status: status, notebook: notebook.String, deleted: deleted.Valid}
	}
	rows.Close()
	for id, info := range infos {
		if info.deleted {
			continue
		}
		if err := adjustCount(ctx, tx, "status", info.status, 1); err != nil {
			return err
		}
		if err := adjustCount(ctx, tx, "notebook", info.notebook, 1); err != nil {
			return err
		}
		tagRows, err := tx.QueryContext(ctx, `SELECT tag FROM tags WHERE note_id = ?`, id)
		if err != nil {
			return err
		}
		for tagRows.Next() {
			var tag string
			if tagRows.Scan(&tag) == nil {
				if err := adjustCount(ctx, tx, "tag", tag, 1); err != nil {
					tagRows.Close()
					return err
				}
			}
		}
		tagRows.Close()
	}
	return nil
}

func rebuildDerivedTx(ctx context.Context, tx *sql.Tx) error {
	if _, err := tx.ExecContext(ctx, `DROP TABLE IF EXISTS notes_fts`); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `CREATE VIRTUAL TABLE notes_fts USING fts5(note_id UNINDEXED, title, body, tokenize='trigram')`); err != nil {
		return err
	}
	rows, err := tx.QueryContext(ctx, `SELECT rowid, id, title_fold, body_fold FROM notes`)
	if err != nil {
		return err
	}
	type ftsRow struct {
		rowid                   int64
		id, titleFold, bodyFold string
	}
	var all []ftsRow
	for rows.Next() {
		var row ftsRow
		if err := rows.Scan(&row.rowid, &row.id, &row.titleFold, &row.bodyFold); err != nil {
			rows.Close()
			return err
		}
		all = append(all, row)
	}
	rows.Close()
	for _, row := range all {
		if _, err := tx.ExecContext(ctx, `INSERT INTO notes_fts(rowid,note_id,title,body) VALUES(?,?,?,?)`, row.rowid, row.id, row.titleFold, row.bodyFold); err != nil {
			return err
		}
	}
	return rebuildCountsTx(ctx, tx)
}

func (r *repository) rebuildDerived(ctx context.Context) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := rebuildDerivedTx(ctx, tx); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *repository) verifyDerived(ctx context.Context) error {
	if _, dirty := r.readMeta(ctx, "fts_dirty"); dirty {
		if err := r.rebuildDerived(ctx); err != nil {
			return err
		}
		if _, err := r.db.ExecContext(ctx, `DELETE FROM meta WHERE key='fts_dirty'`); err != nil {
			return err
		}
	}
	if _, err := r.db.ExecContext(ctx, `SELECT COUNT(*) FROM notes_fts`); err != nil {
		return r.rebuildDerived(ctx)
	}
	if _, err := r.db.ExecContext(ctx, `SELECT COUNT(*) FROM counts`); err != nil {
		return r.rebuildDerived(ctx)
	}
	var noteCount, ftsCount int
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM notes`).Scan(&noteCount)
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM notes_fts`).Scan(&ftsCount); err != nil || ftsCount != noteCount {
		return r.rebuildDerived(ctx)
	}
	var countsRows int
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM counts`).Scan(&countsRows)
	if noteCount > 0 && countsRows == 0 {
		return r.rebuildDerived(ctx)
	}
	return nil
}

func (r *repository) rebuildDerivedCountsOnly(ctx context.Context) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := rebuildCountsTx(ctx, tx); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	return nil
}
