package library

import (
	"context"
	"database/sql"
	"dotnote/internal/adapters/datasources/libraryformat"
	"dotnote/internal/domain"
	"encoding/json"
	"fmt"
	"strings"

	_ "modernc.org/sqlite"
)

func importLibraryTx(ctx context.Context, tx *sql.Tx, lib *domain.Library, parsed rawLibrary) error {
	if _, err := tx.ExecContext(ctx, `INSERT OR REPLACE INTO library_meta(id,extra_json) VALUES(1,?)`, jsonStringObject(parsed.extras.library)); err != nil {
		return err
	}
	names := notebookNameMap(lib.Notebooks)
	for i, book := range lib.Notebooks {
		rawDoc := parsed.bookJSON[book.ID]
		if len(rawDoc) == 0 {
			rawDoc = mergeNotebookRaw(book, parsed.extras.notebooks[book.ID])
		}
		extra := parsed.extras.notebooks[book.ID]
		if len(extra) == 0 {
			extra = json.RawMessage(`{}`)
		}
		if _, err := tx.ExecContext(ctx, `INSERT OR REPLACE INTO notebooks(id,seq,name,name_fold,parent_id,icon,ord,extra_json,notebook_json) VALUES(?,?,?,?,?,?,?,?,?)`,
			book.ID, i, book.Name, fold(book.Name), book.ParentID, book.Icon, book.Order, string(extra), string(rawDoc)); err != nil {
			return err
		}
	}
	for i, note := range lib.Notes {
		rawDoc := parsed.noteJSON[note.ID]
		if len(rawDoc) == 0 {
			rawDoc = mergeNoteRaw(note, parsed.extras.notes[note.ID])
		}
		extra := parsed.extras.notes[note.ID]
		if len(extra) == 0 {
			extra = json.RawMessage(`{}`)
		}
		if err := insertNoteTx(ctx, tx, note, i, names, extra, rawDoc); err != nil {
			return err
		}
	}
	for i, template := range lib.Templates {
		rawDoc := parsed.tmplJSON[template.ID]
		if len(rawDoc) == 0 {
			rawDoc = mergeTemplateRaw(template, parsed.extras.templates[template.ID])
		}
		extra := parsed.extras.templates[template.ID]
		if len(extra) == 0 {
			extra = json.RawMessage(`{}`)
		}
		if err := insertTemplateTx(ctx, tx, template, i, extra, rawDoc); err != nil {
			return err
		}
	}
	for day, dayActivity := range lib.Activity {
		if _, err := tx.ExecContext(ctx, `INSERT OR REPLACE INTO activity(day,created,edited) VALUES(?,?,?)`, day, dayActivity.Created, dayActivity.Edited); err != nil {
			return err
		}
	}
	if lib.ActivityDay != "" {
		for i, id := range lib.ActivityIDs {
			if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO activity_dedupe(day,note_id,position) VALUES(?,?,?)`, lib.ActivityDay, id, i); err != nil {
				return err
			}
		}
	}
	return nil
}

func jsonStringObject(value map[string]json.RawMessage) string {
	if len(value) == 0 {
		return "{}"
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return "{}"
	}
	return string(raw)
}

func mergeRawJSON(base, extra json.RawMessage) json.RawMessage {
	var obj map[string]json.RawMessage
	if json.Unmarshal(base, &obj) != nil || obj == nil {
		obj = map[string]json.RawMessage{}
	}
	if len(extra) > 0 {
		var ex map[string]json.RawMessage
		if json.Unmarshal(extra, &ex) == nil {
			for k, val := range ex {
				if _, exists := obj[k]; !exists {
					obj[k] = val
				}
			}
		}
	}
	out, _ := json.Marshal(obj)
	return out
}

func mergeNotebookRaw(book domain.Notebook, extra json.RawMessage) json.RawMessage {
	base, _ := libraryformat.MarshalNotebook(book)
	return mergeRawJSON(base, extra)
}

func mergeNoteRaw(note domain.Note, extra json.RawMessage) json.RawMessage {
	base, _ := libraryformat.MarshalNote(note)
	return mergeRawJSON(base, extra)
}

func mergeTemplateRaw(tmpl domain.Template, extra json.RawMessage) json.RawMessage {
	base, _ := libraryformat.MarshalTemplate(tmpl)
	return mergeRawJSON(base, extra)
}

func insertNoteTx(ctx context.Context, tx *sql.Tx, note domain.Note, seq any, names map[string]string, extra, rawDoc json.RawMessage) error {
	if len(extra) == 0 {
		extra = json.RawMessage(`{}`)
	}
	if len(rawDoc) == 0 {
		rawDoc = mergeNoteRaw(note, extra)
	}
	tagsFold := make([]string, len(note.Tags))
	for i, tag := range note.Tags {
		tagsFold[i] = fold(tag)
	}
	var notebookID any
	if note.NotebookID != nil {
		notebookID = *note.NotebookID
	}
	var createdAt any
	if note.CreatedAt != nil {
		createdAt = *note.CreatedAt
	}
	var deletedAt any
	if note.DeletedAt != nil {
		deletedAt = *note.DeletedAt
	}
	var sourceTemplate any
	if note.SourceTemplateID != nil {
		sourceTemplate = *note.SourceTemplateID
	}
	pinned, unread := 0, 0
	if note.Pinned != nil && *note.Pinned {
		pinned = 1
	}
	if note.AgentUnread != nil && *note.AgentUnread {
		unread = 1
	}
	published := ""
	if note.Published != nil {
		raw, _ := libraryformat.MarshalPublished(note.Published)
		published = string(raw)
	}
	titleFold, bodyFold := fold(note.Title), fold(note.Body)
	revCount, revSig := revisionSignature(note.Revisions)
	result, err := tx.ExecContext(ctx, `INSERT INTO notes(id,seq,notebook_id,title,body,status_raw,status_fold,updated_at,created_at,deleted_at,pinned,agent_unread,source_template_id,published_json,extra_json,note_json,title_fold,body_fold,title_len,body_len,tags_fold,tag_hash,tag_count,rev_count,rev_sig) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		note.ID, seq, notebookID, note.Title, note.Body, note.Status, fold(string(note.Status)), note.UpdatedAt, createdAt, deletedAt, pinned, unread, sourceTemplate, published, string(extra), string(rawDoc), titleFold, bodyFold, len(note.Title), len(note.Body), strings.Join(tagsFold, " "), int64(hashTags(note.Tags)), len(note.Tags), revCount, revSig)
	if err != nil {
		return err
	}
	rowID, _ := result.LastInsertId()
	if _, err := tx.ExecContext(ctx, `DELETE FROM tags WHERE note_id = ?`, note.ID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM revisions WHERE note_id = ?`, note.ID); err != nil {
		return err
	}
	for i, tag := range note.Tags {
		if _, err := tx.ExecContext(ctx, `INSERT INTO tags(note_id,position,tag,tag_fold) VALUES(?,?,?,?)`, note.ID, i, tag, fold(tag)); err != nil {
			return err
		}
	}
	for i, rev := range note.Revisions {
		if _, err := tx.ExecContext(ctx, `INSERT INTO revisions(note_id,idx,title,body,updated_at,saved_at) VALUES(?,?,?,?,?,?)`, note.ID, i, rev.Title, rev.Body, rev.UpdatedAt, rev.SavedAt); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `INSERT OR REPLACE INTO notes_fts(rowid,note_id,title,body) VALUES(?,?,?,?)`, rowID, note.ID, titleFold, bodyFold); err != nil {
		return err
	}
	return nil
}

func insertTemplateTx(ctx context.Context, tx *sql.Tx, template domain.Template, seq int, extra, rawDoc json.RawMessage) error {
	if len(extra) == 0 {
		extra = json.RawMessage(`{}`)
	}
	if len(rawDoc) == 0 {
		rawDoc = mergeTemplateRaw(template, extra)
	}
	meta := `{}`
	if template.Meta != nil {
		if raw, err := json.Marshal(template.Meta); err == nil {
			meta = string(raw)
		}
	}
	_, err := tx.ExecContext(ctx, `INSERT OR REPLACE INTO templates(id,seq,title,body,category,status,meta_json,agent_instructions,extra_json,template_json) VALUES(?,?,?,?,?,?,?,?,?,?)`,
		template.ID, seq, template.Title, template.Body, template.Category, template.Status, meta, template.AgentInstructions, string(extra), string(rawDoc))
	return err
}

func prepareRestoreFile(ctx context.Context, path string) error {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return err
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if _, err := db.ExecContext(ctx, `PRAGMA journal_mode=DELETE; DROP TABLE IF EXISTS backup_attachments`); err != nil {
		return err
	}
	candidate := &repository{db: db}
	if err := candidate.prepareSchema(ctx, true); err != nil {
		return fmt.Errorf("prepare backup schema: %w", err)
	}
	if err := candidate.loadStateCachesLocked(ctx); err != nil {
		return fmt.Errorf("read backup records: %w", err)
	}
	if err := candidate.verifyDerived(ctx); err != nil {
		return fmt.Errorf("verify backup index: %w", err)
	}
	return nil
}
