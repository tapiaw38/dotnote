package library

import (
	"context"
	"database/sql"
)

func (r *repository) writeMeta(ctx context.Context, key, value string) error {
	_, err := r.db.ExecContext(ctx, `INSERT OR REPLACE INTO meta(key,value) VALUES(?,?)`, key, value)
	return err
}

func (r *repository) readMeta(ctx context.Context, key string) (string, bool) {
	var value string
	if err := r.db.QueryRowContext(ctx, `SELECT value FROM meta WHERE key=?`, key).Scan(&value); err != nil {
		return "", false
	}
	return value, true
}

func (r *repository) hasCanonicalData(ctx context.Context) (bool, error) {
	for _, key := range []string{"migrated_from_json", "initialized"} {
		if _, ok := r.readMeta(ctx, key); ok {
			return true, nil
		}
	}
	for _, table := range []string{"notes", "notebooks", "templates"} {
		var n int
		if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM `+table).Scan(&n); err != nil {
			return false, err
		}
		if n > 0 {
			return true, nil
		}
	}
	return false, nil
}

type queryer interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}
