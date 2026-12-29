package library

import (
	"context"
	"database/sql"
	"dotnote/internal/adapters/datasources/libraryformat"
	"dotnote/internal/domain"
	"encoding/json"
	"strings"

	_ "modernc.org/sqlite"
)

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
