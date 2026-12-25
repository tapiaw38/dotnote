package library

import (
	"context"
	"database/sql"
	"dotnote/internal/adapters/datasources/libraryformat"
	"dotnote/internal/domain"
	"dotnote/internal/platform/utils"
	"fmt"

	_ "modernc.org/sqlite"
)

func notebookNameMap(books []domain.Notebook) map[string]string {
	out := map[string]string{}
	for _, b := range books {
		out[b.ID] = b.Name
	}
	return out
}

func notebookNameOf(names map[string]string, id *string) string {
	if id == nil {
		return ""
	}
	return names[*id]
}

func hashString(value string) uint64 {
	var h uint64 = 14695981039346656037
	for i := 0; i < len(value); i++ {
		h ^= uint64(value[i])
		h *= 1099511628211
	}
	return h
}

func hashTags(tags []string) uint64 {
	var h uint64 = 14695981039346656037
	for _, tag := range tags {
		for i := 0; i < len(tag); i++ {
			h ^= uint64(tag[i])
			h *= 1099511628211
		}
		h ^= 0x1f
		h *= 1099511628211
	}
	return h
}

func publishedString(p *domain.Published) string {
	if p == nil {
		return ""
	}
	raw, _ := libraryformat.MarshalPublished(p)
	return string(raw)
}

func revisionSignature(revisions []domain.Revision) (int, string) {
	if len(revisions) == 0 {
		return 0, ""
	}
	first := revisions[0]
	return len(revisions), fmt.Sprintf("%d|%d|%v|%v|%d", len(first.Title), len(first.Body), first.UpdatedAt, first.SavedAt, len(revisions))
}

func stateOf(n domain.Note, notebookName string) noteState {
	deleted := 0.0
	if n.DeletedAt != nil {
		deleted = *n.DeletedAt
	}
	revCount, revSig := revisionSignature(n.Revisions)
	source := ""
	if n.SourceTemplateID != nil {
		source = *n.SourceTemplateID
	}
	return noteState{
		updatedAt: n.UpdatedAt, createdAt: utils.ValueOrZero(n.CreatedAt),
		titleHash: hashString(n.Title), bodyHash: hashString(n.Body), bodyLen: len(n.Body),
		tagHash: hashTags(n.Tags), tagCount: len(n.Tags),
		status: string(n.Status), notebook: notebookName, notebookID: notebookIDString(n.NotebookID),
		pinned: n.Pinned != nil && *n.Pinned, unread: n.AgentUnread != nil && *n.AgentUnread,
		deleted: deleted, order: utils.ValueOrZero(n.Order), sourceTmpl: source, published: publishedString(n.Published),
		revCount: revCount, revSig: revSig,
	}
}

func sameState(st noteState, n domain.Note, notebookName string) bool {
	if st.updatedAt != n.UpdatedAt || st.createdAt != utils.ValueOrZero(n.CreatedAt) ||
		st.titleHash != hashString(n.Title) || st.bodyLen != len(n.Body) || st.bodyHash != hashString(n.Body) ||
		st.tagHash != hashTags(n.Tags) || st.tagCount != len(n.Tags) ||
		st.status != string(n.Status) || st.notebook != notebookName || st.notebookID != notebookIDString(n.NotebookID) ||
		st.pinned != (n.Pinned != nil && *n.Pinned) ||
		st.unread != (n.AgentUnread != nil && *n.AgentUnread) {
		return false
	}
	deleted := 0.0
	if n.DeletedAt != nil {
		deleted = *n.DeletedAt
	}
	if st.deleted != deleted || st.order != utils.ValueOrZero(n.Order) || st.sourceTmpl != notebookPtrString(n.SourceTemplateID) || st.published != publishedString(n.Published) {
		return false
	}
	revCount, revSig := revisionSignature(n.Revisions)
	return st.revCount == revCount && st.revSig == revSig
}

func notebookPtrString(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}

func (r *repository) loadStateCaches(ctx context.Context) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.loadStateCachesLocked(ctx)
}

func (r *repository) loadStateCachesLocked(ctx context.Context) error {
	if err := r.check(); err != nil {
		return err
	}
	states := map[string]noteState{}
	seqs := map[string]float64{}
	bookNames := map[string]string{}
	bookRows, err := r.db.QueryContext(ctx, `SELECT id, name FROM notebooks`)
	if err == nil {
		for bookRows.Next() {
			var id, name string
			if bookRows.Scan(&id, &name) == nil {
				bookNames[id] = name
			}
		}
		bookRows.Close()
	}
	rows, err := r.db.QueryContext(ctx, `SELECT id, seq, status_raw, updated_at, created_at, deleted_at, pinned, agent_unread, source_template_id, published_json, title, body, body_len, tags_fold, tag_hash, tag_count, rev_count, rev_sig, notebook_id, json_extract(note_json, '$.order') FROM notes`)
	if err != nil {
		return err
	}
	for rows.Next() {
		var id, status, published, title, body, revSig string
		var source sql.NullString
		var seq, updated, created, deleted, order sql.NullFloat64
		var pinned, unread, bodyLen, tagCount, revCount, tagHash int64
		var tagsFold sql.NullString
		var notebook sql.NullString
		if err := rows.Scan(&id, &seq, &status, &updated, &created, &deleted, &pinned, &unread, &source, &published, &title, &body, &bodyLen, &tagsFold, &tagHash, &tagCount, &revCount, &revSig, &notebook, &order); err != nil {
			rows.Close()
			return err
		}
		states[id] = noteState{
			updatedAt: updated.Float64, createdAt: created.Float64, titleHash: hashString(title),
			bodyHash: hashString(body), bodyLen: int(bodyLen), tagHash: uint64(tagHash), tagCount: int(tagCount),
			status: status, notebook: bookNames[notebook.String], notebookID: notebook.String, pinned: pinned != 0,
			unread: unread != 0, deleted: deleted.Float64, order: order.Float64, sourceTmpl: source.String,
			published: published, revCount: int(revCount), revSig: revSig,
		}
		seqs[id] = seq.Float64
	}
	if err := rows.Err(); err != nil {
		return err
	}
	rows.Close()
	r.states = states
	r.seqs = seqs
	_, initialized := r.readMeta(ctx, "initialized")
	_, migrated := r.readMeta(ctx, "migrated_from_json")
	r.initialized = initialized || migrated
	return nil
}

func notebookIDString(id *string) string {
	if id == nil {
		return ""
	}
	return *id
}
