package library

import (
	"context"
	"crypto/sha256"
	"dotnote/internal/adapters/datasources/libraryformat"
	"dotnote/internal/domain"
	"dotnote/internal/platform/fsutil"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

func readMigrationSource(path string) ([]byte, error) {
	info, err := os.Stat(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("notes.json is not a regular file")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return raw, validateSourceJSON(raw)
}

func validateSourceJSON(raw []byte) error {
	if err := libraryformat.ValidateJSON(raw); err != nil {
		return fmt.Errorf("notes.json migration aborted: %w", err)
	}
	return nil
}

func createMigrationBackup(profileDir string, raw []byte, now time.Time) (string, error) {
	dir := filepath.Join(profileDir, "backups")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	name := "notes-" + now.UTC().Format("20060102T150405.000000000Z") + ".json"
	path := filepath.Join(dir, name)
	if err := fsutil.WriteFile(path, raw); err != nil {
		return "", err
	}
	return path, nil
}

func findOrCreateMigrationBackup(profileDir string, raw []byte, now time.Time) (string, error) {
	dir := filepath.Join(profileDir, "backups")
	entries, err := os.ReadDir(dir)
	if err == nil {
		sum := sha256.Sum256(raw)
		for _, entry := range entries {
			if !strings.HasPrefix(entry.Name(), "notes-") || !strings.HasSuffix(entry.Name(), ".json") {
				continue
			}
			data, readErr := os.ReadFile(filepath.Join(dir, entry.Name()))
			if readErr == nil {
				other := sha256.Sum256(data)
				if hex.EncodeToString(sum[:]) == hex.EncodeToString(other[:]) {
					return filepath.Join(dir, entry.Name()), nil
				}
			}
		}
	}
	return createMigrationBackup(profileDir, raw, now)
}

type rawExtras struct {
	library   map[string]json.RawMessage
	notes     map[string]json.RawMessage
	notebooks map[string]json.RawMessage
	templates map[string]json.RawMessage
}

type rawLibrary struct {
	raw          []byte
	lib          domain.Library
	extras       rawExtras
	noteJSON     map[string]json.RawMessage
	bookJSON     map[string]json.RawMessage
	tmplJSON     map[string]json.RawMessage
	hasTemplates bool
}

func parseRawLibrary(raw []byte) (rawLibrary, error) {
	if err := libraryformat.ValidateJSON(raw); err != nil {
		return rawLibrary{}, err
	}
	var lib domain.Library
	if err := libraryformat.UnmarshalLibrary(raw, &lib); err != nil {
		return rawLibrary{}, err
	}
	var root map[string]json.RawMessage
	if err := json.Unmarshal(raw, &root); err != nil {
		return rawLibrary{}, err
	}
	knownRoot := map[string]bool{"notebooks": true, "notes": true, "templates": true, "activity": true, "activityDay": true, "activityIds": true}
	extras := rawExtras{library: map[string]json.RawMessage{}, notes: map[string]json.RawMessage{}, notebooks: map[string]json.RawMessage{}, templates: map[string]json.RawMessage{}}
	for key, value := range root {
		if !knownRoot[key] {
			extras.library[key] = value
		}
	}
	noteJSON := map[string]json.RawMessage{}
	for _, rawNote := range rawArray(root["notes"]) {
		var obj map[string]json.RawMessage
		if json.Unmarshal(rawNote, &obj) != nil {
			continue
		}
		id, _ := decodeRawString(obj["id"])
		noteJSON[id] = rawNote
		extra := map[string]json.RawMessage{}
		knownNote := map[string]bool{"id": true, "notebookId": true, "title": true, "body": true, "tags": true, "status": true, "updatedAt": true, "pinned": true, "sourceTemplateId": true, "createdAt": true, "deletedAt": true, "agentUnread": true, "published": true, "order": true, "revisions": true, "conflictCopy": true}
		for k, v := range obj {
			if !knownNote[k] {
				extra[k] = v
			}
		}
		if len(extra) > 0 {
			extras.notes[id], _ = json.Marshal(extra)
		}
	}
	bookJSON := map[string]json.RawMessage{}
	for _, rawBook := range rawArray(root["notebooks"]) {
		var obj map[string]json.RawMessage
		if json.Unmarshal(rawBook, &obj) != nil {
			continue
		}
		id, _ := decodeRawString(obj["id"])
		bookJSON[id] = rawBook
		extra := map[string]json.RawMessage{}
		knownBook := map[string]bool{"id": true, "name": true, "parentId": true, "icon": true, "order": true}
		for k, v := range obj {
			if !knownBook[k] {
				extra[k] = v
			}
		}
		if len(extra) > 0 {
			extras.notebooks[id], _ = json.Marshal(extra)
		}
	}
	tmplJSON := map[string]json.RawMessage{}
	for _, rawTmpl := range rawArray(root["templates"]) {
		var obj map[string]json.RawMessage
		if json.Unmarshal(rawTmpl, &obj) != nil {
			continue
		}
		id, _ := decodeRawString(obj["id"])
		tmplJSON[id] = rawTmpl
		extra := map[string]json.RawMessage{}
		knownTmpl := map[string]bool{"id": true, "title": true, "body": true, "category": true, "status": true, "meta": true, "agentInstructions": true}
		for k, v := range obj {
			if !knownTmpl[k] {
				extra[k] = v
			}
		}
		if len(extra) > 0 {
			extras.templates[id], _ = json.Marshal(extra)
		}
	}
	_, hasTemplates := root["templates"]
	return rawLibrary{raw: raw, lib: lib, extras: extras, noteJSON: noteJSON, bookJSON: bookJSON, tmplJSON: tmplJSON, hasTemplates: hasTemplates}, nil
}

func rawArray(raw json.RawMessage) []json.RawMessage {
	if len(raw) == 0 {
		return nil
	}
	var list []json.RawMessage
	if json.Unmarshal(raw, &list) != nil {
		return nil
	}
	return list
}

func decodeRawString(raw json.RawMessage) (string, bool) {
	if len(raw) == 0 {
		return "", false
	}
	var s string
	if json.Unmarshal(raw, &s) != nil {
		return "", false
	}
	return s, true
}

func (r *repository) migrateSource(ctx context.Context, source []byte, backup string) error {
	parsed, err := parseRawLibrary(source)
	if err != nil {
		return err
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, table := range []string{"notes", "notebooks", "tags", "revisions", "templates", "activity", "activity_dedupe", "notes_fts", "counts", "library_meta", "meta"} {
		if table == "meta" {
			continue
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM `+table); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `INSERT OR REPLACE INTO meta(key,value) VALUES('schema_version',?)`, SchemaVersion); err != nil {
		return err
	}
	if err := importLibraryTx(ctx, tx, &parsed.lib, parsed); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT OR REPLACE INTO meta(key,value) VALUES('migrated_from_json','true'),('migration_backup',?)`, backup); err != nil {
		return err
	}
	if parsed.hasTemplates {
		if _, err := tx.ExecContext(ctx, `INSERT OR REPLACE INTO meta(key,value) VALUES('templates_present','true')`); err != nil {
			return err
		}
	}
	exported, err := exportRawQ(ctx, tx)
	if err != nil {
		return err
	}
	if err := verifyRoundTrip(source, exported); err != nil {
		return err
	}
	if err := rebuildDerivedTx(ctx, tx); err != nil {
		return err
	}
	return tx.Commit()
}

func verifyRoundTrip(source, exported []byte) error {
	var a, b any
	if err := json.Unmarshal(source, &a); err != nil {
		return err
	}
	if err := json.Unmarshal(exported, &b); err != nil {
		return err
	}
	if !reflect.DeepEqual(a, b) {
		return errors.New("migration verification failed: canonical read differs from source")
	}
	if err := libraryformat.ValidateJSON(exported); err != nil {
		return fmt.Errorf("migration verification failed: %w", err)
	}
	return nil
}
