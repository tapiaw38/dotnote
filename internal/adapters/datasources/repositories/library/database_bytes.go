package library

import (
	"context"
	"database/sql"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"dotnote/internal/platform/libraryfile"
	"os"
)

func connect(ctx context.Context, path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path+"?_txlock=immediate")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if _, err := db.ExecContext(ctx, `PRAGMA busy_timeout = 5000; PRAGMA journal_mode = WAL; PRAGMA synchronous = NORMAL; PRAGMA foreign_keys = OFF;`); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func (r *repository) OwnsFile(path string) bool {
	return libraryfile.Owns(r.profileDir, path)
}

func (r *repository) DatabaseBytes(ctx context.Context) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.writeMu.Lock()
	defer r.writeMu.Unlock()
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.path == "" {
		return nil, apperrors.NewApplicationError(mappings.LibraryProfileUnavailableError, nil)
	}
	if r.db == nil {
		return os.ReadFile(r.path)
	}
	if err := r.db.Close(); err != nil {
		return nil, err
	}
	r.db = nil
	data, readErr := os.ReadFile(r.path)
	r.db, r.err = connect(context.WithoutCancel(ctx), r.path)
	return data, readErr
}
