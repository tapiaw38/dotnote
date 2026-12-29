package library

import (
	"context"
	"database/sql"
	"dotnote/internal/domain"
	"dotnote/internal/platform/fsutil"
	"errors"
	"os"
	"path/filepath"
	"strings"

	_ "modernc.org/sqlite"
)

func (r *repository) SnapshotBytes(ctx context.Context) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.check(); err != nil {
		return nil, err
	}
	dir, err := os.MkdirTemp("", "dotnote-snapshot-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	target := filepath.Join(dir, "library.sqlite")
	escaped := strings.ReplaceAll(target, "'", "''")
	if _, err := r.db.ExecContext(ctx, `VACUUM INTO '`+escaped+`'`); err != nil {
		return nil, err
	}
	data, err := os.ReadFile(target)
	if err != nil {
		return nil, err
	}
	return data, nil
}

func openSnapshot(ctx context.Context, data []byte) (*repository, string, error) {
	if len(data) < 16 || string(data[:15]) != "SQLite format 3" {
		return nil, "", errors.New("The selected file is not a valid SQLite library snapshot.")
	}
	dir, err := os.MkdirTemp("", "dotnote-snapshot-read-")
	if err != nil {
		return nil, "", err
	}
	path := filepath.Join(dir, "library.sqlite")
	if err := fsutil.WriteFile(path, data); err != nil {
		os.RemoveAll(dir)
		return nil, "", err
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		os.RemoveAll(dir)
		return nil, "", err
	}
	db.SetMaxOpenConns(1)
	var check string
	if err := db.QueryRowContext(ctx, `PRAGMA integrity_check`).Scan(&check); err != nil || check != "ok" {
		db.Close()
		os.RemoveAll(dir)
		return nil, "", errors.New("The selected SQLite library snapshot is corrupt.")
	}
	repo := &repository{db: db, path: path, profileDir: dir, states: map[string]noteState{}, seqs: map[string]float64{}}
	version, ok := repo.readMeta(ctx, "schema_version")
	if !ok {
		db.Close()
		os.RemoveAll(dir)
		return nil, "", errors.New("The selected SQLite library snapshot has no schema version.")
	}
	if version > SchemaVersion {
		db.Close()
		os.RemoveAll(dir)
		return nil, "", errors.New("The backup schema version is not supported by this version of Dotnote.")
	}
	for _, table := range []string{"notes", "notebooks", "tags", "revisions", "templates"} {
		var name string
		if err := db.QueryRowContext(ctx, `SELECT name FROM sqlite_master WHERE type='table' AND name=?`, table).Scan(&name); err != nil {
			db.Close()
			os.RemoveAll(dir)
			return nil, "", errors.New("The selected SQLite library snapshot is incomplete.")
		}
	}
	if _, err := repo.GetLibrary(ctx); err != nil {
		db.Close()
		os.RemoveAll(dir)
		return nil, "", errors.New("The selected SQLite library snapshot is invalid.")
	}
	return repo, dir, nil
}

func (r *repository) SnapshotLibrary(ctx context.Context, data []byte) (*domain.Library, error) {
	repo, dir, err := openSnapshot(ctx, data)
	if err != nil {
		return nil, err
	}
	defer func() {
		repo.Close()
		os.RemoveAll(dir)
	}()
	return repo.GetLibrary(ctx)
}

func ValidateSnapshotBytes(ctx context.Context, data []byte) error {
	repo, dir, err := openSnapshot(ctx, data)
	if err != nil {
		return err
	}
	repo.Close()
	os.RemoveAll(dir)
	return nil
}
