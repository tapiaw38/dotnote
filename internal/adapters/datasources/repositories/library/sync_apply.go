package library

import (
	"context"
	"database/sql"
	"errors"
	"strconv"

	"dotnote/internal/domain"
)

func (r *repository) ApplyRemote(ctx context.Context, libraryID string, bases []domain.SyncBase, apply domain.SyncApply) error {
	if apply == nil {
		return errors.New("sync apply is required")
	}
	return r.writeRemote(ctx, libraryID, func(tx *sql.Tx) (*domain.Library, []domain.SyncBase, int64, []domain.SyncKey, error) {
		lib, err := readLibrary(ctx, tx)
		if err != nil {
			return nil, nil, 0, nil, err
		}
		current, err := readSyncBases(ctx, tx, bases)
		if err != nil {
			return nil, nil, 0, nil, err
		}
		return apply(lib, current)
	})
}

func (r *repository) writeRemote(ctx context.Context, libraryID string, next func(*sql.Tx) (*domain.Library, []domain.SyncBase, int64, []domain.SyncKey, error)) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.writeMu.Lock()
	defer r.writeMu.Unlock()
	tx, derivedOK, err := r.beginWrite(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := requireSyncTx(ctx, tx, libraryID); err != nil {
		return err
	}
	lib, bases, cursor, settled, err := next(tx)
	if err != nil {
		return err
	}
	if lib == nil {
		return errors.New("sync apply returned no library")
	}
	if err := saveLibraryTx(ctx, tx, lib, derivedOK); err != nil {
		return err
	}
	if err := saveSyncBasesTx(ctx, tx, bases); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT OR REPLACE INTO meta(key,value) VALUES('sync_cursor',?)`, strconv.FormatInt(cursor, 10)); err != nil {
		return err
	}
	if err := clearSettledTx(ctx, tx, settled); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := tx.Commit(); err != nil {
		return err
	}
	if !derivedOK {
		if err := r.rebuildDerived(ctx); err != nil {
			r.derivedNote = "Search index unavailable; using canonical scan."
		}
	}
	return nil
}

func readSyncBases(ctx context.Context, tx *sql.Tx, wanted []domain.SyncBase) ([]domain.SyncBase, error) {
	bases := make([]domain.SyncBase, 0, len(wanted))
	for _, key := range wanted {
		var base domain.SyncBase
		err := tx.QueryRowContext(ctx, `SELECT kind, id, revision, base_json FROM sync_entities WHERE kind=? AND id=?`, key.Kind, key.ID).Scan(&base.Kind, &base.ID, &base.Revision, &base.BaseJSON)
		if err == sql.ErrNoRows {
			bases = append(bases, domain.SyncBase{Kind: key.Kind, ID: key.ID})
			continue
		}
		if err != nil {
			return nil, err
		}
		bases = append(bases, base)
	}
	return bases, nil
}

func saveSyncBasesTx(ctx context.Context, tx *sql.Tx, bases []domain.SyncBase) error {
	for _, base := range bases {
		if _, err := tx.ExecContext(ctx, `INSERT INTO sync_entities(kind,id,revision,base_json) VALUES(?,?,?,?) ON CONFLICT(kind,id) DO UPDATE SET revision=excluded.revision, base_json=excluded.base_json`, base.Kind, base.ID, base.Revision, base.BaseJSON); err != nil {
			return err
		}
	}
	return nil
}

func clearSettledTx(ctx context.Context, tx *sql.Tx, settled []domain.SyncKey) error {
	for _, key := range settled {
		if _, err := tx.ExecContext(ctx, `DELETE FROM sync_dirty WHERE kind=? AND id=?`, key.Kind, key.ID); err != nil {
			return err
		}
	}
	return nil
}
