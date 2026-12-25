package bridge

import (
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"strings"

	"dotnote/internal/domain"
	"dotnote/internal/usecases/agent/core"

	"github.com/google/uuid"
)

func directNoteID(result map[string]any) string {
	if id, ok := result["id"].(string); ok {
		return id
	}
	return ""
}

func (s *Service) directWriteTool(lib *domain.Library, c *session, tool string, input map[string]any) (map[string]any, error) {
	now := s.now().UnixMilli()
	if tool == "create_note" {
		notebook, _ := input["notebookId"].(string)
		title, _ := input["title"].(string)
		body, bodyOK := input["body"].(string)
		if !s.scope[notebook] || !hasBook(lib, notebook) {
			return nil, apperrors.NewApplicationError(mappings.AgentScopeNotFoundError, nil)
		}
		if strings.TrimSpace(title) == "" || core.Len(title) > 180 || !bodyOK || core.Len(body) > core.MaxBody {
			return nil, apperrors.NewApplicationError(mappings.AgentNoteTextInvalidError, nil)
		}
		id := uuid.NewString()
		created := float64(now)
		unread := true
		note := domain.Note{ID: id, NotebookID: &notebook, Title: strings.TrimSpace(title), Body: body, Tags: []string{}, Status: "Active", UpdatedAt: created, CreatedAt: &created, AgentUnread: &unread}
		if template, _ := input["templateId"].(string); template != "" {
			if !isBuiltin(template) {
				return nil, apperrors.NewApplicationError(mappings.AgentTemplateNotFoundError, nil)
			}
			note.SourceTemplateID = &template
		}
		err := s.library.Update(func(current *domain.Library) error {
			if !s.scope[notebook] || !hasBook(current, notebook) {
				return apperrors.NewApplicationError(mappings.AgentScopeNotFoundError, nil)
			}
			current.Notes = append([]domain.Note{note}, current.Notes...)
			return nil
		})
		if err != nil {
			return nil, err
		}
		return map[string]any{"id": id, "status": "saved", "note": noteView(note)}, nil
	}
	ref, isString := input["noteId"].(string)
	if !isString || core.Len(ref) > 8192 {
		return nil, apperrors.NewApplicationError(mappings.AgentNoteReferenceInvalidError, nil)
	}
	id := resolveNoteID(ref)
	var note *domain.Note
	for i := range lib.Notes {
		n := &lib.Notes[i]
		if n.ID == id && n.DeletedAt == nil && n.NotebookID != nil && s.scope[*n.NotebookID] {
			note = n
			break
		}
	}
	if note == nil {
		return nil, apperrors.NewApplicationError(mappings.AgentNoteNotFoundError, nil)
	}
	versionID, _ := input["version"].(string)
	entry, exists := c.Versions[id]
	if !exists || entry.ID != versionID || s.now().After(entry.Expires) || !sameSnapshot(entry.Snapshot, note) {
		return nil, apperrors.NewApplicationError(mappings.AgentVersionConflictError, nil)
	}
	targetNotebook := ""
	if tool == "move_note" {
		targetNotebook, _ = input["notebookId"].(string)
		if !s.scope[targetNotebook] || !hasBook(lib, targetNotebook) {
			return nil, apperrors.NewApplicationError(mappings.AgentScopeNotFoundError, nil)
		}
	}
	var nextTitle, nextBody, nextStatus string
	var nextTags []string
	var nextNotebook *string
	switch tool {
	case "update_note":
		title, hasTitle := input["title"].(string)
		body, hasBody := input["body"].(string)
		if !hasTitle && !hasBody {
			return nil, apperrors.NewApplicationError(mappings.AgentUpdateFieldsInvalidError, nil)
		}
		if hasTitle && (strings.TrimSpace(title) == "" || core.Len(title) > 180) {
			return nil, apperrors.NewApplicationError(mappings.AgentTitleInvalidError, nil)
		}
		if hasBody && core.Len(body) > core.MaxBody {
			return nil, apperrors.NewApplicationError(mappings.AgentBodyInvalidError, nil)
		}
		nextTitle, nextBody = note.Title, note.Body
		if hasTitle {
			nextTitle = strings.TrimSpace(title)
		}
		if hasBody {
			nextBody = body
		}
	case "move_note":
		dest := targetNotebook
		nextNotebook = &dest
	case "trash_note":
	case "set_note_tags":
		raw, ok := input["tags"].([]any)
		if !ok {
			return nil, apperrors.NewApplicationError(mappings.AgentTagsInvalidError, nil)
		}
		seen := map[string]bool{}
		for _, v := range raw {
			tag, ok := v.(string)
			tag = strings.TrimSpace(tag)
			if !ok || tag == "" || len(tag) > 64 || seen[tag] {
				continue
			}
			seen[tag] = true
			nextTags = append(nextTags, tag)
		}
	case "set_note_status":
		status, _ := input["status"].(string)
		if !domain.NoteStatus(status).Valid() {
			return nil, apperrors.NewApplicationError(mappings.NoteStatusInvalidError, nil).WithMessage("Invalid note status.")
		}
		nextStatus = status
	default:
		return nil, apperrors.NewApplicationError(mappings.AgentWriteToolInvalidError, nil)
	}
	var updated domain.Note
	err := s.library.Update(func(current *domain.Library) error {
		var target *domain.Note
		for i := range current.Notes {
			n := &current.Notes[i]
			if n.ID == id && n.DeletedAt == nil && n.NotebookID != nil && s.scope[*n.NotebookID] {
				target = n
				break
			}
		}
		if target == nil || !sameSnapshot(entry.Snapshot, target) {
			return apperrors.NewApplicationError(mappings.AgentVersionConflictError, nil)
		}
		if tool == "move_note" && !hasBook(current, targetNotebook) {
			return apperrors.NewApplicationError(mappings.AgentScopeNotFoundError, nil)
		}
		RememberRevision(target, now, true)
		switch tool {
		case "update_note":
			target.Title = nextTitle
			target.Body = nextBody
		case "move_note":
			target.NotebookID = nextNotebook
		case "trash_note":
			deleted := float64(now)
			target.DeletedAt = &deleted
		case "set_note_tags":
			target.Tags = nextTags
		case "set_note_status":
			target.Status = domain.NoteStatus(nextStatus)
		}
		if target.CreatedAt == nil {
			created := target.UpdatedAt
			target.CreatedAt = &created
		}
		if tool != "trash_note" {
			target.UpdatedAt = float64(now)
		}
		unread := true
		target.AgentUnread = &unread
		updated = *target
		return nil
	})
	if err != nil {
		return nil, err
	}
	return map[string]any{"id": id, "status": "saved", "note": noteView(updated)}, nil
}

func resolveNoteID(ref string) string {
	link, ok := parseReference(ref)
	if ok {
		return link
	}
	return strings.TrimSpace(ref)
}

func parseReference(ref string) (string, bool) {
	ref = strings.TrimSpace(ref)
	if strings.HasPrefix(ref, "dotnote:") {
		id := strings.TrimPrefix(ref, "dotnote:")
		if i := strings.IndexByte(id, '#'); i >= 0 {
			id = id[:i]
		}
		if len(id) == 36 {
			return strings.ToLower(id), true
		}
	}
	if strings.HasPrefix(ref, "[") {
		if start := strings.LastIndex(ref, "dotnote:"); start >= 0 {
			id := ref[start+len("dotnote:"):]
			if end := strings.IndexAny(id, ")#"); end >= 0 {
				id = id[:end]
			}
			if len(id) == 36 {
				return strings.ToLower(id), true
			}
		}
	}
	return "", false
}

func noteView(n domain.Note) map[string]any {
	return map[string]any{
		"id": n.ID, "title": n.Title, "body": n.Body, "notebookId": n.NotebookID,
		"status": n.Status, "tags": n.Tags, "updatedAt": n.UpdatedAt,
	}
}
