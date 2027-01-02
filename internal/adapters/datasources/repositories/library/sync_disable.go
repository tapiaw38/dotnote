package library

import (
	"context"
	"database/sql"
	"strconv"
	"time"
)

func (r *repository) DisableSync(ctx context.Context) error {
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
	return clearSyncState(ctx, r.db)
}

func clearSyncState(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := clearSyncStateTx(ctx, tx); err != nil {
		return err
	}
	return tx.Commit()
}

func clearSyncStateTx(ctx context.Context, tx *sql.Tx) error {
	for _, statement := range []string{
		`DELETE FROM sync_entities`,
		`DELETE FROM sync_dirty`,
		`DELETE FROM sync_inflight`,
		`DELETE FROM sync_blobs`,
		`DELETE FROM meta WHERE key IN ('sync_enabled','sync_user_id','sync_library_id','sync_cursor','sync_last_synced')`,
	} {
		if _, err := tx.ExecContext(ctx, statement); err != nil {
			return err
		}
	}
	return nil
}

func clearRestoredSync(ctx context.Context, path string) error {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return err
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := clearSyncStateTx(ctx, tx); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM attachment_orphans`); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT OR REPLACE INTO meta(key,value) VALUES('trash_purge_from',?)`, strconv.FormatInt(time.Now().UnixMilli(), 10)); err != nil {
		return err
	}
	return tx.Commit()
}
