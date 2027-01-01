package library

import (
	"context"
	"database/sql"
)

func (r *repository) EnableSync(ctx context.Context, userID, libraryID string) error {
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
	if _, err := tx.ExecContext(ctx, `DELETE FROM sync_entities`); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM sync_dirty`); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM sync_inflight`); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM sync_blobs`); err != nil {
		return err
	}
	if err := markAllTx(ctx, tx); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM meta WHERE key='sync_last_synced'`); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT OR REPLACE INTO meta(key,value) VALUES('sync_enabled','true'),('sync_user_id',?),('sync_library_id',?),('sync_cursor','0')`, userID, libraryID); err != nil {
		return err
	}
	return tx.Commit()
}

func markAllTx(ctx context.Context, tx *sql.Tx) error {
	for _, item := range []struct{ kind, query string }{
		{"note", `SELECT id FROM notes`},
		{"notebook", `SELECT id FROM notebooks`},
		{"template", `SELECT id FROM templates`},
	} {
		rows, err := tx.QueryContext(ctx, item.query)
		if err != nil {
			return err
		}
		var ids []string
		for rows.Next() {
			var id string
			if err := rows.Scan(&id); err != nil {
				rows.Close()
				return err
			}
			ids = append(ids, id)
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return err
		}
		rows.Close()
		for _, id := range ids {
			if err := markDirtyTx(ctx, tx, item.kind, id); err != nil {
				return err
			}
		}
	}
	return nil
}

func markDirtyTx(ctx context.Context, tx *sql.Tx, kind, id string) error {
	if _, err := tx.ExecContext(ctx, `UPDATE meta SET value=CAST(CAST(value AS INTEGER)+1 AS TEXT) WHERE key='sync_stamp'`); err != nil {
		return err
	}
	var stamp int64
	if err := tx.QueryRowContext(ctx, `SELECT CAST(value AS INTEGER) FROM meta WHERE key='sync_stamp'`).Scan(&stamp); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `INSERT INTO sync_dirty(kind,id,stamp) VALUES(?,?,?) ON CONFLICT(kind,id) DO UPDATE SET stamp=excluded.stamp`, kind, id, stamp)
	return err
}
