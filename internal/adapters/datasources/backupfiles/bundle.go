package backupfiles

import (
	"database/sql"
	"errors"
	"os"
	"path/filepath"

	"dotnote/internal/platform/fsutil"

	_ "modernc.org/sqlite"
)

type Blob struct {
	ID   string
	Data []byte
}

func (s *Store) Bundle(raw []byte, blobs []Blob, missing []string) ([]byte, error) {
	return withSnapshot(raw, func(db *sql.DB) error {
		if _, err := db.Exec(`PRAGMA journal_mode=DELETE`); err != nil {
			return err
		}
		tx, err := db.Begin()
		if err != nil {
			return err
		}
		defer tx.Rollback()
		if _, err := tx.Exec(`CREATE TABLE backup_attachments (id TEXT PRIMARY KEY, data BLOB NOT NULL)`); err != nil {
			return err
		}
		for _, blob := range blobs {
			if _, err := tx.Exec(`INSERT INTO backup_attachments(id,data) VALUES (?,?)`, blob.ID, blob.Data); err != nil {
				return err
			}
		}
		if len(missing) > 0 {
			if _, err := tx.Exec(`CREATE TABLE backup_missing_attachments (id TEXT PRIMARY KEY)`); err != nil {
				return err
			}
			for _, id := range missing {
				if _, err := tx.Exec(`INSERT INTO backup_missing_attachments(id) VALUES (?)`, id); err != nil {
					return err
				}
			}
		}
		return tx.Commit()
	})
}

func (s *Store) Unbundle(raw []byte) ([]Blob, error) {
	var blobs []Blob
	_, err := withSnapshot(raw, func(db *sql.DB) error {
		var table int
		err := db.QueryRow(`SELECT 1 FROM sqlite_master WHERE type='table' AND name='backup_attachments'`).Scan(&table)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		rows, err := db.Query(`SELECT id,data FROM backup_attachments`)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var blob Blob
			if err := rows.Scan(&blob.ID, &blob.Data); err != nil {
				return err
			}
			blobs = append(blobs, blob)
		}
		return rows.Err()
	})
	return blobs, err
}

func (s *Store) MissingAttachments(raw []byte) ([]string, error) {
	var ids []string
	_, err := withSnapshot(raw, func(db *sql.DB) error {
		var table int
		err := db.QueryRow(`SELECT 1 FROM sqlite_master WHERE type='table' AND name='backup_missing_attachments'`).Scan(&table)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		rows, err := db.Query(`SELECT id FROM backup_missing_attachments`)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id string
			if err := rows.Scan(&id); err != nil {
				return err
			}
			ids = append(ids, id)
		}
		return rows.Err()
	})
	return ids, err
}

func withSnapshot(raw []byte, use func(*sql.DB) error) ([]byte, error) {
	dir, err := os.MkdirTemp("", "dotnote-backup-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "backup.sqlite")
	if err := fsutil.WriteFile(path, raw); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	if err := use(db); err != nil {
		db.Close()
		return nil, err
	}
	if err := db.Close(); err != nil {
		return nil, err
	}
	return os.ReadFile(path)
}
