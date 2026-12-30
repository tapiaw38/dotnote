package bridge

import (
	"dotnote/internal/domain"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"

	"github.com/google/uuid"
)

func (s *Service) helloLocked(call toolCall) (any, error) {
	client := call.client
	if client.Client.Name != "" {
		return nil, apperrors.NewApplicationError(mappings.AgentSessionConflictError, nil)
	}
	client.Client.Name = clean(call.input["name"])
	if client.Client.Name == "" {
		client.Client.Name = "MCP client"
	}
	client.Client.Project = clean(call.input["project"])
	client.Client.ConnectedAt = s.now().UnixMilli()
	s.recordLocked(client.Client.Name, "connected", "", call.sessionID)
	s.connectedLocked(call.sessionID, client.Client)
	return map[string]any{"ready": true, "directWrite": s.directWriteLocked()}, nil
}

func (s *Service) listTemplatesLocked() (any, error) {
	var lib *domain.Library
	if s.settingsValue.ShareCustomTemplates {
		var err error
		lib, err = s.library.Load()
		if err != nil {
			return nil, err
		}
	}
	catalog := s.templateCatalogLocked(lib)
	out := make([]TemplateOutputData, len(catalog))
	for i, t := range catalog {
		out[i] = toTemplateOutputData(t)
	}
	return map[string]any{"templates": out}, nil
}

func (s *Service) listNotebooksLocked(lib *domain.Library, bound []string) any {
	books := []NotebookOutputData{}
	for _, b := range lib.Notebooks {
		if s.scope[b.ID] {
			parent := b.ParentID
			if parent != nil && !s.scope[*parent] {
				parent = nil
			}
			books = append(books, NotebookOutputData{ID: b.ID, Name: b.Name, ParentID: parent})
		}
	}
	return map[string]any{"notebooks": books, "proposalsEnabled": s.writes, "linkedNotebookIds": s.linkedLocked(lib, bound)}
}

func (s *Service) searchNotesLocked(call toolCall) (any, error) {
	result, err := s.search(call.lib, call.input)
	if err != nil {
		return nil, err
	}
	s.recordLocked(call.client.Client.Name, "searched", "", call.sessionID)
	return map[string]any{"notes": result}, nil
}

func (s *Service) readNoteLocked(call toolCall) (any, error) {
	result, err := s.read(call.lib, call.client, call.input)
	if err != nil {
		return nil, err
	}
	s.recordLocked(call.client.Client.Name, "read", result["id"].(string), call.sessionID)
	return result, nil
}

func (s *Service) readAttachmentToolLocked(call toolCall) (any, error) {
	result, noteID, err := s.readAttachment(call.lib, call.input)
	if err != nil {
		return nil, err
	}
	s.recordLocked(call.client.Client.Name, "read", noteID, call.sessionID)
	return result, nil
}

func (s *Service) writeToolLocked(call toolCall) (any, error) {
	if !s.directWriteLocked() {
		return nil, apperrors.NewApplicationError(mappings.AgentDirectWriteForbiddenError, nil)
	}
	switch call.tool {
	case "add_attachment":
		return s.addAttachmentToolLocked(call)
	case "create_notebook":
		return s.createNotebookToolLocked(call)
	default:
		return s.directNoteToolLocked(call)
	}
}

func (s *Service) addAttachmentToolLocked(call toolCall) (any, error) {
	result, err := s.addAttachment(call.lib, call.client, call.input)
	if err != nil {
		return nil, err
	}
	s.recordLocked(call.client.Client.Name, "write", directNoteID(result), call.sessionID)
	return result, nil
}

func (s *Service) createNotebookToolLocked(call toolCall) (any, error) {
	parent, name, err := notebookArguments(call.input)
	if err != nil {
		return nil, err
	}
	if err := s.checkNotebookLocked(call.lib, parent, name); err != nil {
		return nil, err
	}
	book, err := s.createNotebookLocked(parent, name)
	if err != nil {
		return nil, err
	}
	s.recordLocked(call.client.Client.Name, "write", "", call.sessionID)
	return map[string]any{"id": book.ID, "notebookId": book.ID, "status": "saved", "notebook": NotebookOutputData{ID: book.ID, Name: book.Name, ParentID: book.ParentID}}, nil
}

func (s *Service) directNoteToolLocked(call toolCall) (any, error) {
	result, err := s.directWriteTool(call.lib, call.client, call.tool, call.input)
	if err != nil {
		return nil, err
	}
	s.recordLocked(call.client.Client.Name, "write", directNoteID(result), call.sessionID)
	return result, nil
}

func (s *Service) proposeToolLocked(call toolCall) (any, error) {
	if !s.writes {
		return nil, apperrors.NewApplicationError(mappings.AgentAccessLockedError, nil)
	}
	if len(s.pending) >= maxPending {
		return nil, apperrors.NewApplicationError(mappings.AgentQueueConflictError, nil)
	}
	proposal, err := s.propose(call.lib, call.client, call.tool, call.input)
	if err != nil {
		return nil, err
	}
	if proposal.Kind == "create" || proposal.Kind == "patch" {
		origin, originErr := requestOrigin(call.client, call.input, s.now().UnixMilli())
		if originErr != nil {
			return nil, originErr
		}
		proposal.Origin = proposalOrigin(origin)
	}
	proposal.ID = uuid.NewString()
	proposal.Name = call.client.Client.Name
	proposal.SessionID = call.sessionID
	proposal.CreatedAt = s.now().UnixMilli()
	s.pending[proposal.ID] = proposal
	s.persistPendingLocked()
	s.proposedLocked()
	s.recordLocked(call.client.Client.Name, "proposed", proposal.NoteID, call.sessionID)
	return map[string]any{"proposalId": proposal.ID, "status": "pending", "message": "The user must review and accept this proposal in Dotnote. Nothing was changed."}, nil
}
