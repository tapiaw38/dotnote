package library

import (
	"context"
	"database/sql"
	"errors"
)

var ErrSyncInactive = errors.New("sync is not active")

func requireSyncTx(ctx context.Context, tx *sql.Tx, libraryID string) error {
	var enabled string
	err := tx.QueryRowContext(ctx, `SELECT value FROM meta WHERE key='sync_enabled'`).Scan(&enabled)
	if err == sql.ErrNoRows || enabled != "true" {
		return ErrSyncInactive
	}
	if err != nil {
		return err
	}
	var stored string
	err = tx.QueryRowContext(ctx, `SELECT value FROM meta WHERE key='sync_library_id'`).Scan(&stored)
	if err == sql.ErrNoRows || libraryID == "" || stored != libraryID {
		return ErrSyncInactive
	}
	return err
}
