package library

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"strconv"
	"time"

	"dotnote/internal/domain"
)

func (r *repository) PurgeTrash(ctx context.Context, now time.Time) error {
	return r.write(ctx, func(tx *sql.Tx) (*domain.Library, error) {
		lib, err := readLibrary(ctx, tx)
		if err != nil {
			return nil, err
		}
		var raw string
		err = tx.QueryRowContext(ctx, `SELECT value FROM meta WHERE key='trash_purge_from'`).Scan(&raw)
		if errors.Is(err, sql.ErrNoRows) {
			_, err = tx.ExecContext(ctx, `INSERT INTO meta(key,value) VALUES('trash_purge_from',?)`, strconv.FormatInt(now.UnixMilli(), 10))
			return lib, err
		}
		if err != nil {
			return nil, err
		}
		from, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return nil, err
		}
		cutoff := now.Add(-30 * 24 * time.Hour).UnixMilli()
		if from >= cutoff {
			return nil, nil
		}
		original := len(lib.Notes)
		lib.Notes = slices.DeleteFunc(lib.Notes, func(note domain.Note) bool {
			return note.DeletedAt != nil && *note.DeletedAt < float64(cutoff)
		})
		if len(lib.Notes) == original {
			return nil, nil
		}
		return lib, nil
	})
}
