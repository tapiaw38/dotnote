package library

import (
	"context"
	"dotnote/internal/platform/fsutil"
	"dotnote/internal/platform/libraryfile"
	"errors"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

func OpenRepository(ctx context.Context, profileDir, notesPath string) (Repository, error) {
	r := &repository{path: libraryfile.Path(profileDir), profileDir: profileDir, notesPath: notesPath, states: map[string]noteState{}, seqs: map[string]float64{}}
	fi, statErr := os.Stat(r.path)
	exists := statErr == nil && fi.Size() > 0
	if statErr != nil && !os.IsNotExist(statErr) {
		return nil, statErr
	}
	var source []byte
	if !exists {
		var err error
		if source, err = prepareNewProfile(profileDir, notesPath); err != nil {
			return nil, err
		}
	}
	if err := r.openDatabase(ctx, exists, source); err != nil {
		return nil, err
	}
	if err := r.migrateIfEmpty(ctx, exists, source); err != nil {
		return nil, err
	}
	if err := r.loadOpened(ctx); err != nil {
		return nil, err
	}
	return r, nil
}

func prepareNewProfile(profileDir, notesPath string) ([]byte, error) {
	if _, err := os.Stat(filepath.Join(profileDir, ".library-migrated")); err == nil {
		return nil, errors.New("canonical library database missing; restore a SQLite backup")
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	source, err := readMigrationSource(notesPath)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(profileDir, 0o700); err != nil {
		return nil, err
	}
	if source != nil {
		if _, err := createMigrationBackup(profileDir, source, time.Now()); err != nil {
			return nil, err
		}
	}
	return source, nil
}

func (r *repository) openDatabase(ctx context.Context, exists bool, source []byte) error {
	db, err := connect(ctx, r.path)
	if err != nil {
		if !exists {
			removeSQLiteFiles(r.path)
		}
		return err
	}
	r.db = db
	if err := r.prepareSchema(ctx, exists); err != nil {
		db.Close()
		r.db = nil
		if !exists {
			removeSQLiteFiles(r.path)
		}
		return err
	}
	if !exists && source == nil {
		if err := r.writeMeta(ctx, "schema_version", SchemaVersion); err != nil {
			db.Close()
			removeSQLiteFiles(r.path)
			return err
		}
	}
	return nil
}

func (r *repository) migrateIfEmpty(ctx context.Context, exists bool, source []byte) error {
	db := r.db
	hasData, err := r.hasCanonicalData(ctx)
	if err != nil {
		db.Close()
		return err
	}
	if exists && !hasData {
		source, err = readMigrationSource(r.notesPath)
		if err != nil {
			db.Close()
			return err
		}
	}
	if !hasData && source != nil {
		backup, err := findOrCreateMigrationBackup(r.profileDir, source, time.Now())
		if err != nil {
			db.Close()
			return err
		}
		if err := r.migrateSource(ctx, source, backup); err != nil {
			db.Close()
			if !exists {
				removeSQLiteFiles(r.path)
			}
			return err
		}
	} else if !hasData {
		if err := r.writeMeta(ctx, "schema_version", SchemaVersion); err != nil {
			db.Close()
			return err
		}
	}
	return nil
}

func (r *repository) loadOpened(ctx context.Context) error {
	db := r.db
	if err := r.loadStateCaches(ctx); err != nil {
		db.Close()
		return err
	}
	if _, migrated := r.readMeta(ctx, "migrated_from_json"); migrated {
		marker := filepath.Join(r.profileDir, ".library-migrated")
		if _, err := os.Stat(marker); os.IsNotExist(err) {
			if err := fsutil.WriteFile(marker, []byte("SQLite migration completed\n")); err != nil {
				db.Close()
				return err
			}
		} else if err != nil {
			db.Close()
			return err
		}
	}
	if err := r.verifyDerived(ctx); err != nil {
		r.derivedNote = "Search index was rebuilt from canonical records."
	}
	return nil
}

func removeSQLiteFiles(path string) {
	_ = os.Remove(path)
	_ = os.Remove(path + "-wal")
	_ = os.Remove(path + "-shm")
}
