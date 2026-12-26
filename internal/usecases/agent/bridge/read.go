package bridge

import (
	"time"

	"dotnote/internal/domain"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"dotnote/internal/platform/search"
	"dotnote/internal/platform/utils"
	"dotnote/internal/usecases/agent/core"

	"github.com/google/uuid"
)

const versionTTL = 10 * time.Minute

type NoteSnapshot struct {
	ID         string  `json:"id"`
	Title      string  `json:"title"`
	Body       string  `json:"body"`
	NotebookID *string `json:"notebookId"`
	UpdatedAt  float64 `json:"updatedAt"`
	Status     string  `json:"status"`
}

type version struct {
	ID       string
	Expires  time.Time
	Snapshot NoteSnapshot
}

func (s *Service) SetOutliner(outline func(string) []core.Section) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.outline = outline
}

func (s *Service) search(lib *domain.Library, input map[string]any) ([]map[string]any, error) {
	query, queryOK := input["query"].(string)
	if _, exists := input["query"]; exists && !queryOK {
		return nil, apperrors.NewApplicationError(mappings.AgentQueryInvalidError, nil)
	}
	if core.Len(query) > 512 {
		return nil, apperrors.NewApplicationError(mappings.AgentQueryInvalidError, nil)
	}
	limit := 20
	if v, ok := input["limit"]; ok {
		n, ok := number(v)
		if !ok || n < 1 || n > 40 {
			return nil, apperrors.NewApplicationError(mappings.AgentLimitInvalidError, nil)
		}
		limit = n
	}
	var book *string
	if v, ok := input["notebookId"]; ok && v != nil {
		id, ok := v.(string)
		if !ok || !s.scope[id] {
			return nil, apperrors.NewApplicationError(mappings.AgentScopeNotFoundError, nil)
		}
		book = &id
	}
	filtered := &domain.Library{}
	for _, b := range lib.Notebooks {
		if s.scope[b.ID] {
			filtered.Notebooks = append(filtered.Notebooks, b)
		}
	}
	for _, n := range lib.Notes {
		if n.NotebookID != nil && s.scope[*n.NotebookID] && (book == nil || *n.NotebookID == *book) {
			filtered.Notes = append(filtered.Notes, n)
		}
	}
	notes := search.VisibleNotes(filtered, search.Options{NotebookID: book, Search: query, Order: "updated-desc"})
	if len(notes) > limit {
		notes = notes[:limit]
	}
	out := make([]map[string]any, 0, len(notes))
	for _, n := range notes {
		out = append(out, map[string]any{"id": n.ID, "uri": "dotnote:" + n.ID, "title": n.Title, "notebookId": n.NotebookID, "status": n.Status, "tags": n.Tags, "updatedAt": n.UpdatedAt, "excerpt": jsSlice(n.Body, 200)})
	}
	return out, nil
}

func (s *Service) read(lib *domain.Library, c *session, input map[string]any) (map[string]any, error) {
	link, err := noteReference(input)
	if err != nil {
		return nil, err
	}
	note := s.sharedNoteLocked(lib, link.ID)
	if note == nil {
		return nil, apperrors.NewApplicationError(mappings.AgentNoteNotFoundError, nil)
	}
	if core.Len(note.Body) > core.MaxBody {
		return nil, apperrors.NewApplicationError(mappings.AgentNoteSizeInvalidError, nil)
	}
	snap := snapshot(note)
	token := uuid.NewString()
	if _, exists := c.Versions[note.ID]; !exists {
		c.VersionOrder = append(c.VersionOrder, note.ID)
	}
	c.Versions[note.ID] = version{ID: token, Expires: s.now().Add(versionTTL), Snapshot: snap}
	for len(c.Versions) > 30 && len(c.VersionOrder) > 0 {
		oldest := c.VersionOrder[0]
		c.VersionOrder = c.VersionOrder[1:]
		delete(c.Versions, oldest)
	}
	result := map[string]any{"id": note.ID, "title": note.Title, "body": note.Body, "notebookId": note.NotebookID, "updatedAt": note.UpdatedAt, "status": note.Status, "uri": "dotnote:" + note.ID, "version": token, "tags": note.Tags}
	if link.Anchor != "" {
		var headings []core.Section
		if s.outline != nil {
			headings = s.outline(note.Body)
		}
		fragment, err := core.ResolveFragment(note.Body, link.Anchor, headings)
		if err != nil {
			return nil, err
		}
		result["fragment"] = fragment
	}
	if note.SourceTemplateID != nil {
		for _, template := range builtinTemplates() {
			if template.ID == *note.SourceTemplateID {
				result["sourceTemplate"] = toTemplateOutputData(template)
				break
			}
		}
	}
	return result, nil
}

func snapshot(n *domain.Note) NoteSnapshot {
	var notebookID *string
	if n.NotebookID != nil {
		value := *n.NotebookID
		notebookID = &value
	}
	return NoteSnapshot{ID: n.ID, Title: n.Title, Body: n.Body, NotebookID: notebookID, UpdatedAt: n.UpdatedAt, Status: string(n.Status)}
}

func sameSnapshot(a NoteSnapshot, n *domain.Note) bool {
	return n != nil && n.DeletedAt == nil && n.ID == a.ID && n.Title == a.Title && n.Body == a.Body && utils.SameValue(n.NotebookID, a.NotebookID) && n.UpdatedAt == a.UpdatedAt && string(n.Status) == a.Status
}

func jsSlice(v string, n int) string {
	if core.Len(v) <= n {
		return v
	}
	count := 0
	for i, r := range v {
		count += 1
		if r > 0xffff {
			count++
		}
		if count > n {
			return v[:i]
		}
	}
	return v
}
