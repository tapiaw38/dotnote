package library

import (
	"context"
	"database/sql"
	"dotnote/internal/platform/fsutil"
	"dotnote/internal/platform/search"
	"errors"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

type noteState struct {
	updatedAt  float64
	createdAt  float64
	titleHash  uint64
	bodyHash   uint64
	bodyLen    int
	tagHash    uint64
	tagCount   int
	status     string
	notebook   string
	notebookID string
	pinned     bool
	unread     bool
	deleted    float64
	order      float64
	sourceTmpl string
	published  string
	revCount   int
	revSig     string
}

func fold(value string) string { return search.Fold(value) }

func Blocked(err error) Repository {
	return BlockedAt("", "", err)
}

func BlockedAt(profileDir, notesPath string, err error) Repository {
	if err == nil {
		err = errors.New("canonical library database is unavailable")
	}
	path := ""
	if profileDir != "" {
		path = filepath.Join(profileDir, "library.sqlite")
	}
	return &repository{err: err, profileDir: profileDir, notesPath: notesPath, path: path, states: map[string]noteState{}, seqs: map[string]float64{}}
}

func (r *repository) check() error {
	if r == nil {
		return errors.New("canonical library database is unavailable")
	}
	if r.err != nil {
		return r.err
	}
	if r.db == nil {
		return errors.New("canonical library database is unavailable")
	}
	return nil
}

func (r *repository) DBPath() string { return r.path }

func (r *repository) Notice() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.derivedNote
}

func OpenRepository(ctx context.Context, profileDir, notesPath string) (Repository, error) {
	r := &repository{path: filepath.Join(profileDir, "library.sqlite"), profileDir: profileDir, notesPath: notesPath, states: map[string]noteState{}, seqs: map[string]float64{}}
	fi, statErr := os.Stat(r.path)
	exists := statErr == nil && fi.Size() > 0
	if statErr != nil && !os.IsNotExist(statErr) {
		return nil, statErr
	}
	var source []byte
	if !exists {
		if _, err := os.Stat(filepath.Join(profileDir, ".library-migrated")); err == nil {
			return nil, errors.New("canonical library database missing; restore a SQLite backup")
		} else if !os.IsNotExist(err) {
			return nil, err
		}
		var err error
		source, err = readMigrationSource(notesPath)
		if err != nil {
			return nil, err
		}
	}
	if !exists {
		if err := os.MkdirAll(profileDir, 0o700); err != nil {
			return nil, err
		}
		if source != nil {
			if _, err := createMigrationBackup(profileDir, source, time.Now()); err != nil {
				return nil, err
			}
		}
	}
	db, err := sql.Open("sqlite", r.path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if _, err := db.ExecContext(ctx, `PRAGMA busy_timeout = 5000; PRAGMA journal_mode = WAL; PRAGMA synchronous = NORMAL; PRAGMA foreign_keys = OFF;`); err != nil {
		db.Close()
		if !exists {
			removeSQLiteFiles(r.path)
		}
		return nil, err
	}
	r.db = db
	if err := r.prepareSchema(ctx, exists); err != nil {
		db.Close()
		r.db = nil
		if !exists {
			removeSQLiteFiles(r.path)
		}
		return nil, err
	}
	if !exists && source == nil {
		if err := r.writeMeta(ctx, "schema_version", SchemaVersion); err != nil {
			db.Close()
			removeSQLiteFiles(r.path)
			return nil, err
		}
	}

	hasData, err := r.hasCanonicalData(ctx)
	if err != nil {
		db.Close()
		return nil, err
	}
	if exists && !hasData {

		source, err = readMigrationSource(notesPath)
		if err != nil {
			db.Close()
			return nil, err
		}
	}
	if !hasData && source != nil {
		backup, err := findOrCreateMigrationBackup(profileDir, source, time.Now())
		if err != nil {
			db.Close()
			return nil, err
		}
		if err := r.migrateSource(ctx, source, backup); err != nil {
			db.Close()
			if !exists {
				removeSQLiteFiles(r.path)
			}
			return nil, err
		}
	} else if !hasData {

		if err := r.writeMeta(ctx, "schema_version", SchemaVersion); err != nil {
			db.Close()
			return nil, err
		}
	}
	if err := r.loadStateCaches(ctx); err != nil {
		db.Close()
		return nil, err
	}
	if _, migrated := r.readMeta(ctx, "migrated_from_json"); migrated {
		marker := filepath.Join(profileDir, ".library-migrated")
		if _, err := os.Stat(marker); os.IsNotExist(err) {
			if err := fsutil.WriteFile(marker, []byte("SQLite migration completed\n")); err != nil {
				db.Close()
				return nil, err
			}
		} else if err != nil {
			db.Close()
			return nil, err
		}
	}
	if err := r.verifyDerived(ctx); err != nil {

		r.derivedNote = "Search index was rebuilt from canonical records."
	}
	return r, nil
}

func removeSQLiteFiles(path string) {
	_ = os.Remove(path)
	_ = os.Remove(path + "-wal")
	_ = os.Remove(path + "-shm")
}

func (r *repository) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.db != nil {
		err := r.db.Close()
		r.db = nil
		return err
	}
	return nil
}

func (r *repository) HasLibrary(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.check(); err != nil {
		return err
	}
	var one int
	return r.db.QueryRowContext(ctx, `SELECT 1 FROM meta LIMIT 1`).Scan(&one)
}
