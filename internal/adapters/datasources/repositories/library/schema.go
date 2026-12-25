package library

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	_ "modernc.org/sqlite"
)

const SchemaVersion = "2"

const schema = `
CREATE TABLE IF NOT EXISTS meta (key TEXT PRIMARY KEY, value TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS library_meta (id INTEGER PRIMARY KEY CHECK (id = 1), extra_json TEXT NOT NULL DEFAULT '{}');
CREATE TABLE IF NOT EXISTS notebooks (
 id TEXT PRIMARY KEY,
 seq INTEGER NOT NULL DEFAULT 0,
 name TEXT NOT NULL,
 name_fold TEXT NOT NULL,
 parent_id TEXT,
 icon TEXT,
 ord REAL,
 extra_json TEXT NOT NULL DEFAULT '{}',
 notebook_json TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS notes (
 id TEXT PRIMARY KEY,
 seq REAL NOT NULL DEFAULT 0,
 notebook_id TEXT,
 title TEXT NOT NULL,
 body TEXT NOT NULL,
 status_raw TEXT NOT NULL,
 status_fold TEXT NOT NULL,
 updated_at REAL NOT NULL DEFAULT 0,
 created_at REAL,
 deleted_at REAL,
 pinned INTEGER NOT NULL DEFAULT 0,
 agent_unread INTEGER NOT NULL DEFAULT 0,
 source_template_id TEXT,
 published_json TEXT NOT NULL DEFAULT '',
 extra_json TEXT NOT NULL DEFAULT '{}',
 note_json TEXT NOT NULL,
 title_fold TEXT NOT NULL,
 body_fold TEXT NOT NULL,
 title_len INTEGER NOT NULL DEFAULT 0,
 body_len INTEGER NOT NULL DEFAULT 0,
 tags_fold TEXT NOT NULL DEFAULT '',
 tag_hash INTEGER NOT NULL DEFAULT 0,
 tag_count INTEGER NOT NULL DEFAULT 0,
 rev_count INTEGER NOT NULL DEFAULT 0,
 rev_sig TEXT NOT NULL DEFAULT ''
);
CREATE TABLE IF NOT EXISTS tags (note_id TEXT NOT NULL, position INTEGER NOT NULL, tag TEXT NOT NULL, tag_fold TEXT NOT NULL, PRIMARY KEY(note_id, position));
CREATE INDEX IF NOT EXISTS tags_note_idx ON tags(note_id);
CREATE INDEX IF NOT EXISTS tags_tag_idx ON tags(tag);
CREATE INDEX IF NOT EXISTS tags_fold_idx ON tags(tag_fold);
CREATE TABLE IF NOT EXISTS revisions (note_id TEXT NOT NULL, idx INTEGER NOT NULL, title TEXT NOT NULL, body TEXT NOT NULL, updated_at REAL NOT NULL, saved_at REAL NOT NULL, PRIMARY KEY(note_id, idx));
CREATE INDEX IF NOT EXISTS revisions_note_idx ON revisions(note_id);
CREATE TABLE IF NOT EXISTS templates (
 id TEXT PRIMARY KEY,
 seq INTEGER NOT NULL DEFAULT 0,
 title TEXT NOT NULL,
 body TEXT NOT NULL,
 category TEXT NOT NULL DEFAULT '',
 status TEXT NOT NULL DEFAULT '',
 meta_json TEXT NOT NULL DEFAULT '{}',
 agent_instructions TEXT NOT NULL DEFAULT '',
 extra_json TEXT NOT NULL DEFAULT '{}',
 template_json TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS activity (day TEXT PRIMARY KEY, created INTEGER NOT NULL DEFAULT 0, edited INTEGER NOT NULL DEFAULT 0);
CREATE TABLE IF NOT EXISTS activity_dedupe (day TEXT NOT NULL, note_id TEXT NOT NULL, position INTEGER NOT NULL DEFAULT 0, PRIMARY KEY(day, note_id));
CREATE TABLE IF NOT EXISTS counts (kind TEXT NOT NULL, key TEXT NOT NULL, value INTEGER NOT NULL, PRIMARY KEY(kind, key));
CREATE INDEX IF NOT EXISTS notes_notebook_idx ON notes(notebook_id);
CREATE VIRTUAL TABLE IF NOT EXISTS notes_fts USING fts5(note_id UNINDEXED, title, body, tokenize='trigram');
`

func (r *repository) prepareSchema(ctx context.Context, existed bool) error {
	if !existed {
		tx, err := r.db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		defer tx.Rollback()
		if _, err := tx.ExecContext(ctx, schema); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT OR REPLACE INTO meta(key,value) VALUES('schema_version',?)`, SchemaVersion); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO library_meta(id,extra_json) VALUES(1,'{}')`); err != nil {
			return err
		}
		return tx.Commit()
	}
	var version string
	if err := r.db.QueryRowContext(ctx, `SELECT value FROM meta WHERE key='schema_version'`).Scan(&version); err != nil {
		if strings.Contains(err.Error(), "no such table") {

			tx, txErr := r.db.BeginTx(ctx, nil)
			if txErr != nil {
				return txErr
			}
			defer tx.Rollback()
			if _, txErr = tx.ExecContext(ctx, schema); txErr != nil {
				return txErr
			}
			if _, txErr = tx.ExecContext(ctx, `INSERT OR REPLACE INTO meta(key,value) VALUES('schema_version',?)`, SchemaVersion); txErr != nil {
				return txErr
			}
			return tx.Commit()
		}
		return err
	}
	if version == SchemaVersion {
		return r.ensureSchemaObjects(ctx)
	}
	if version > SchemaVersion {
		return errors.New("library database schema is newer than this version of Dotnote")
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, schema); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT OR REPLACE INTO meta(key,value) VALUES('schema_version',?)`, SchemaVersion); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO library_meta(id,extra_json) VALUES(1,'{}')`); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	return nil
}

func (r *repository) ensureSchemaObjects(ctx context.Context) error {

	_, err := r.db.ExecContext(ctx, schema)
	return err
}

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
