package bridge

import (
	"strings"

	"dotnote/internal/domain"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"dotnote/internal/usecases/agent/core"
)

const (
	maxReference = 8192
	maxTitle     = 180
)

type newNote struct {
	notebookID string
	title      string
	body       string
	templateID string
}

func noteReference(input map[string]any) (core.NoteLink, error) {
	ref, ok := input["noteId"].(string)
	if !ok || core.Len(ref) > maxReference {
		return core.NoteLink{}, apperrors.NewApplicationError(mappings.AgentNoteReferenceInvalidError, nil)
	}
	if link, ok := core.ParseNoteReference(ref); ok {
		return link, nil
	}
	return core.NoteLink{ID: strings.TrimSpace(ref)}, nil
}

func (s *Service) sharedNoteLocked(lib *domain.Library, id string) *domain.Note {
	note := lib.NoteByID(id)
	if note == nil || note.Trashed() || note.NotebookID == nil || !s.scope[*note.NotebookID] {
		return nil
	}
	return note
}

func (s *Service) readVersionLocked(c *session, id string, input map[string]any) (NoteSnapshot, bool) {
	versionID, _ := input["version"].(string)
	entry, exists := c.Versions[id]
	if !exists || entry.ID != versionID || s.now().After(entry.Expires) {
		return NoteSnapshot{}, false
	}
	return entry.Snapshot, true
}

func (s *Service) noteToChangeLocked(lib *domain.Library, c *session, input map[string]any, stale mappings.ErrorDetails) (*domain.Note, NoteSnapshot, error) {
	link, err := noteReference(input)
	if err != nil {
		return nil, NoteSnapshot{}, err
	}
	note := s.sharedNoteLocked(lib, link.ID)
	if note == nil {
		return nil, NoteSnapshot{}, apperrors.NewApplicationError(mappings.AgentNoteNotFoundError, nil)
	}
	read, ok := s.readVersionLocked(c, note.ID, input)
	if !ok || !sameSnapshot(read, note) {
		return nil, NoteSnapshot{}, apperrors.NewApplicationError(stale, nil)
	}
	return note, read, nil
}

func (s *Service) newNoteLocked(lib *domain.Library, input map[string]any) (newNote, error) {
	notebook, _ := input["notebookId"].(string)
	title, _ := input["title"].(string)
	body, bodyOK := input["body"].(string)
	template, _ := input["templateId"].(string)
	title = strings.TrimSpace(title)
	if !s.scope[notebook] || !lib.HasNotebook(notebook) {
		return newNote{}, apperrors.NewApplicationError(mappings.AgentScopeNotFoundError, nil)
	}
	if !validTitle(title) || !bodyOK || core.Len(body) > core.MaxBody {
		return newNote{}, apperrors.NewApplicationError(mappings.AgentNoteTextInvalidError, nil)
	}
	if template != "" {
		entry, ok := s.templateByIDLocked(lib, template)
		if !ok {
			return newNote{}, apperrors.NewApplicationError(mappings.AgentTemplateNotFoundError, nil)
		}
		if entry.custom {
			body, _ = (domain.Note{Body: body}).SplitAgentInstructions()
		}
	}
	return newNote{notebookID: notebook, title: title, body: body, templateID: template}, nil
}

func validTitle(title string) bool { return title != "" && core.Len(title) <= maxTitle }
