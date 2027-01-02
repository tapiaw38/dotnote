package library

import (
	"context"
	"database/sql"
)

const syncSchema = `
CREATE TABLE IF NOT EXISTS sync_entities (
 kind TEXT NOT NULL,
 id TEXT NOT NULL,
 revision INTEGER NOT NULL DEFAULT 0,
 base_json TEXT NOT NULL DEFAULT '',
 PRIMARY KEY(kind, id)
);
CREATE TABLE IF NOT EXISTS sync_dirty (
 kind TEXT NOT NULL,
 id TEXT NOT NULL,
 stamp INTEGER NOT NULL,
 PRIMARY KEY(kind, id)
);
CREATE TABLE IF NOT EXISTS sync_inflight (
 kind TEXT NOT NULL,
 id TEXT NOT NULL,
 object_id TEXT NOT NULL,
 revision INTEGER NOT NULL,
 content_json TEXT NOT NULL,
 PRIMARY KEY(kind, id)
);
CREATE TABLE IF NOT EXISTS sync_blobs (
 entity_id TEXT PRIMARY KEY,
 revision INTEGER NOT NULL,
 object_id TEXT NOT NULL DEFAULT '',
 deleted INTEGER NOT NULL DEFAULT 0,
 unreferenced_since INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS attachment_aliases (
 source_id TEXT PRIMARY KEY,
 stored_id TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS attachment_orphans (
 id TEXT PRIMARY KEY,
 unreferenced_since INTEGER NOT NULL
);
`

const syncTriggers = `
CREATE TRIGGER IF NOT EXISTS notes_sync_insert AFTER INSERT ON notes BEGIN
 UPDATE meta SET value=CAST(CAST(value AS INTEGER)+1 AS TEXT) WHERE key='sync_stamp';
 INSERT INTO sync_dirty(kind,id,stamp) VALUES('note', NEW.id, (SELECT CAST(value AS INTEGER) FROM meta WHERE key='sync_stamp'))
 ON CONFLICT(kind,id) DO UPDATE SET stamp=excluded.stamp;
END;
CREATE TRIGGER IF NOT EXISTS notes_sync_update AFTER UPDATE ON notes BEGIN
 UPDATE meta SET value=CAST(CAST(value AS INTEGER)+1 AS TEXT) WHERE key='sync_stamp';
 INSERT INTO sync_dirty(kind,id,stamp) VALUES('note', NEW.id, (SELECT CAST(value AS INTEGER) FROM meta WHERE key='sync_stamp'))
 ON CONFLICT(kind,id) DO UPDATE SET stamp=excluded.stamp;
END;
CREATE TRIGGER IF NOT EXISTS notes_sync_delete AFTER DELETE ON notes BEGIN
 UPDATE meta SET value=CAST(CAST(value AS INTEGER)+1 AS TEXT) WHERE key='sync_stamp';
 INSERT INTO sync_dirty(kind,id,stamp) VALUES('note', OLD.id, (SELECT CAST(value AS INTEGER) FROM meta WHERE key='sync_stamp'))
 ON CONFLICT(kind,id) DO UPDATE SET stamp=excluded.stamp;
END;
CREATE TRIGGER IF NOT EXISTS notebooks_sync_insert AFTER INSERT ON notebooks BEGIN
 UPDATE meta SET value=CAST(CAST(value AS INTEGER)+1 AS TEXT) WHERE key='sync_stamp';
 INSERT INTO sync_dirty(kind,id,stamp) VALUES('notebook', NEW.id, (SELECT CAST(value AS INTEGER) FROM meta WHERE key='sync_stamp'))
 ON CONFLICT(kind,id) DO UPDATE SET stamp=excluded.stamp;
END;
CREATE TRIGGER IF NOT EXISTS notebooks_sync_update AFTER UPDATE ON notebooks BEGIN
 UPDATE meta SET value=CAST(CAST(value AS INTEGER)+1 AS TEXT) WHERE key='sync_stamp';
 INSERT INTO sync_dirty(kind,id,stamp) VALUES('notebook', NEW.id, (SELECT CAST(value AS INTEGER) FROM meta WHERE key='sync_stamp'))
 ON CONFLICT(kind,id) DO UPDATE SET stamp=excluded.stamp;
END;
CREATE TRIGGER IF NOT EXISTS notebooks_sync_delete AFTER DELETE ON notebooks BEGIN
 UPDATE meta SET value=CAST(CAST(value AS INTEGER)+1 AS TEXT) WHERE key='sync_stamp';
 INSERT INTO sync_dirty(kind,id,stamp) VALUES('notebook', OLD.id, (SELECT CAST(value AS INTEGER) FROM meta WHERE key='sync_stamp'))
 ON CONFLICT(kind,id) DO UPDATE SET stamp=excluded.stamp;
END;
CREATE TRIGGER IF NOT EXISTS templates_sync_insert AFTER INSERT ON templates BEGIN
 UPDATE meta SET value=CAST(CAST(value AS INTEGER)+1 AS TEXT) WHERE key='sync_stamp';
 INSERT INTO sync_dirty(kind,id,stamp) VALUES('template', NEW.id, (SELECT CAST(value AS INTEGER) FROM meta WHERE key='sync_stamp'))
 ON CONFLICT(kind,id) DO UPDATE SET stamp=excluded.stamp;
END;
CREATE TRIGGER IF NOT EXISTS templates_sync_update AFTER UPDATE ON templates BEGIN
 UPDATE meta SET value=CAST(CAST(value AS INTEGER)+1 AS TEXT) WHERE key='sync_stamp';
 INSERT INTO sync_dirty(kind,id,stamp) VALUES('template', NEW.id, (SELECT CAST(value AS INTEGER) FROM meta WHERE key='sync_stamp'))
 ON CONFLICT(kind,id) DO UPDATE SET stamp=excluded.stamp;
END;
CREATE TRIGGER IF NOT EXISTS templates_sync_delete AFTER DELETE ON templates BEGIN
 UPDATE meta SET value=CAST(CAST(value AS INTEGER)+1 AS TEXT) WHERE key='sync_stamp';
 INSERT INTO sync_dirty(kind,id,stamp) VALUES('template', OLD.id, (SELECT CAST(value AS INTEGER) FROM meta WHERE key='sync_stamp'))
 ON CONFLICT(kind,id) DO UPDATE SET stamp=excluded.stamp;
END;
`

func ensureSyncSchemaTx(ctx context.Context, tx *sql.Tx) error {
	if _, err := tx.ExecContext(ctx, syncSchema); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO meta(key,value) VALUES('sync_stamp','0')`); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, syncTriggers)
	return err
}
