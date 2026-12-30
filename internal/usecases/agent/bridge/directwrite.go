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
		origin, err := requestOrigin(c, input, now)
		if err != nil {
			return nil, err
		}
		draft, err := s.newNoteLocked(lib, input)
		if err != nil {
			return nil, err
		}
		id := uuid.NewString()
		created := float64(now)
		unread := true
		note := domain.Note{ID: id, NotebookID: &draft.notebookID, Title: draft.title, Body: draft.body, Tags: []string{}, Status: "Active", UpdatedAt: created, CreatedAt: &created, AgentUnread: &unread, Origin: origin}
		if draft.templateID != "" {
			note.SourceTemplateID = &draft.templateID
		}
		err = s.library.Update(func(current *domain.Library) error {
			if !current.HasNotebook(draft.notebookID) {
				return apperrors.NewApplicationError(mappings.AgentScopeNotFoundError, nil)
			}
			if draft.templateID != "" {
				if _, ok := s.templateByIDLocked(current, draft.templateID); !ok {
					return apperrors.NewApplicationError(mappings.AgentTemplateNotFoundError, nil)
				}
			}
			current.Notes = append([]domain.Note{note}, current.Notes...)
			return nil
		})
		if err != nil {
			return nil, err
		}
		return map[string]any{"id": id, "status": "saved", "note": noteView(note)}, nil
	}
	note, read, err := s.noteToChangeLocked(lib, c, input, mappings.AgentVersionConflictError)
	if err != nil {
		return nil, err
	}
	id := note.ID
	targetNotebook := ""
	if tool == "move_note" {
		targetNotebook, _ = input["notebookId"].(string)
		if !s.scope[targetNotebook] || !lib.HasNotebook(targetNotebook) {
			return nil, apperrors.NewApplicationError(mappings.AgentScopeNotFoundError, nil)
		}
	}
	var nextTitle, nextBody, nextStatus string
	var origin *domain.NoteOrigin
	var nextTags []string
	var nextNotebook *string
	switch tool {
	case "update_note":
		title, hasTitle := input["title"].(string)
		body, hasBody := input["body"].(string)
		if !hasTitle && !hasBody {
			return nil, apperrors.NewApplicationError(mappings.AgentUpdateFieldsInvalidError, nil)
		}
		if hasTitle && !validTitle(strings.TrimSpace(title)) {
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
		if nextTitle != note.Title || nextBody != note.Body {
			origin, err = requestOrigin(c, input, now)
			if err != nil {
				return nil, err
			}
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
	err = s.library.Update(func(current *domain.Library) error {
		target := s.sharedNoteLocked(current, id)
		if target == nil || !sameSnapshot(read, target) {
			return apperrors.NewApplicationError(mappings.AgentVersionConflictError, nil)
		}
		if tool == "move_note" && !current.HasNotebook(targetNotebook) {
			return apperrors.NewApplicationError(mappings.AgentScopeNotFoundError, nil)
		}
		rememberText(target, now)
		switch tool {
		case "update_note":
			target.Title = nextTitle
			target.Body = nextBody
			if origin != nil {
				target.Origin = origin
			}
		case "move_note":
			target.MoveTo(nextNotebook)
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

func noteView(n domain.Note) map[string]any {
	return map[string]any{
		"id": n.ID, "title": n.Title, "body": n.Body, "notebookId": n.NotebookID,
		"status": n.Status, "tags": n.Tags, "updatedAt": n.UpdatedAt,
	}
}
