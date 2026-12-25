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

func (r *repository) RestoreSnapshotBytes(ctx context.Context, data []byte) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.writeMu.Lock()
	defer r.writeMu.Unlock()
	if err := ValidateSnapshotBytes(ctx, data); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	profileDir := r.profileDir
	if profileDir == "" && r.path != "" {
		profileDir = filepath.Dir(r.path)
	}
	if profileDir == "" {
		return errors.New("canonical library profile is unavailable")
	}
	if err := os.MkdirAll(profileDir, 0o700); err != nil {
		return err
	}
	target := filepath.Join(profileDir, "library.sqlite")
	temp, err := os.CreateTemp(profileDir, ".library-restore-*.sqlite")
	if err != nil {
		return err
	}
	tempName := temp.Name()
	if _, err := temp.Write(data); err != nil {
		temp.Close()
		_ = os.Remove(tempName)
		return err
	}
	if err := temp.Sync(); err != nil {
		temp.Close()
		_ = os.Remove(tempName)
		return err
	}
	if err := temp.Close(); err != nil {
		_ = os.Remove(tempName)
		return err
	}
	defer removeSQLiteFiles(tempName)
	if err := prepareRestoreFile(ctx, tempName); err != nil {
		return err
	}
	wasOpen := r.db != nil
	if wasOpen {
		var busy, logFrames, checkpointed int
		if err := r.db.QueryRowContext(ctx, `PRAGMA wal_checkpoint(TRUNCATE)`).Scan(&busy, &logFrames, &checkpointed); err != nil {
			return err
		}
		if busy != 0 {
			return errors.New("cannot restore while the library is in use")
		}
		if err := r.db.Close(); err != nil {
			return err
		}
		r.db = nil
	}
	if err := os.Rename(tempName, target); err != nil {
		if wasOpen {
			r.db, r.err = sql.Open("sqlite", target)
			if r.db != nil {
				r.db.SetMaxOpenConns(1)
			}
		}
		return err
	}

	_ = os.Remove(target + "-wal")
	_ = os.Remove(target + "-shm")
	r.path = target
	db, err := sql.Open("sqlite", target)
	if err != nil {
		r.err = err
		return err
	}
	db.SetMaxOpenConns(1)
	if _, err := db.ExecContext(ctx, `PRAGMA busy_timeout = 5000; PRAGMA journal_mode = WAL; PRAGMA synchronous = NORMAL; PRAGMA foreign_keys = OFF;`); err != nil {
		db.Close()
		r.err = err
		return err
	}
	r.db = db
	r.err = nil
	if err := r.loadStateCachesLocked(ctx); err != nil {
		db.Close()
		r.db = nil
		r.err = err
		return err
	}
	if err := r.verifyDerived(ctx); err != nil {
		r.derivedNote = "Search index was rebuilt from canonical records after restore."
	}
	return nil
}
