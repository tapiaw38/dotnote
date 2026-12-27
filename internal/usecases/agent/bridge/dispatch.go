package bridge

import (
	"strings"

	"dotnote/internal/domain"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"

	"github.com/google/uuid"
)

type NotebookOutputData struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	ParentID *string `json:"parentId"`
}

func (s *Service) Dispatch(sessionID, tool string, input map[string]any) (any, error) {
	if tool == "sync_note" {
		return s.syncNote(sessionID, input)
	}
	if tool == "read_backlinks" {
		return s.readBacklinks(sessionID, input)
	}
	if tool == "propose_link_folder" {
		return s.proposeLink(sessionID, input)
	}
	var bound []string
	if linker := s.folderLinker(); tool == "list_notebooks" && linker != nil {
		bound = linker.LinkedNotebooks()
	}
	var wrote func()
	defer func() {
		if wrote != nil {
			wrote()
		}
	}()
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.enabledLocked() {
		return nil, apperrors.NewApplicationError(mappings.AgentAccessForbiddenError, nil)
	}
	client := s.sessions[sessionID]
	if client == nil {
		return nil, apperrors.NewApplicationError(mappings.AgentSessionInvalidError, nil)
	}
	if tool == "hello" {
		if client.Client.Name != "" {
			return nil, apperrors.NewApplicationError(mappings.AgentSessionConflictError, nil)
		}
		client.Client.Name = clean(input["name"])
		if client.Client.Name == "" {
			client.Client.Name = "MCP client"
		}
		client.Client.Project = clean(input["project"])
		client.Client.ConnectedAt = s.now().UnixMilli()
		s.recordLocked(client.Client.Name, "connected", "", sessionID)
		s.connectedLocked(sessionID, client.Client)
		return map[string]any{"ready": true, "directWrite": s.directWriteLocked()}, nil
	}
	if client.Client.Name == "" {
		return nil, apperrors.NewApplicationError(mappings.AgentSessionInvalidError, nil)
	}
	if tool == "capabilities" {
		return map[string]any{"directWrite": s.directWriteLocked()}, nil
	}
	if tool == "list_templates" {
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
	if tool == "proposal_status" {
		return s.proposalStatusLocked(sessionID, input)
	}
	lib, err := s.library.Load()
	if err != nil {
		return nil, err
	}
	switch tool {
	case "list_notebooks":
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
		return map[string]any{"notebooks": books, "proposalsEnabled": s.writes, "linkedNotebookIds": s.linkedLocked(lib, bound)}, nil
	case "search_notes":
		result, err := s.search(lib, input)
		if err != nil {
			return nil, err
		}
		s.recordLocked(client.Client.Name, "searched", "", sessionID)
		return map[string]any{"notes": result}, nil
	case "read_note":
		result, err := s.read(lib, client, input)
		if err != nil {
			return nil, err
		}
		s.recordLocked(client.Client.Name, "read", result["id"].(string), sessionID)
		return result, nil
	case "read_attachment":
		result, noteID, err := s.readAttachment(lib, input)
		if err != nil {
			return nil, err
		}
		s.recordLocked(client.Client.Name, "read", noteID, sessionID)
		return result, nil
	case "add_attachment":
		if !s.directWriteLocked() {
			return nil, apperrors.NewApplicationError(mappings.AgentDirectWriteForbiddenError, nil)
		}
		result, err := s.addAttachment(lib, client, input)
		if err != nil {
			return nil, err
		}
		s.recordLocked(client.Client.Name, "write", directNoteID(result), sessionID)
		wrote = s.onLibrary
		return result, nil
	case "create_notebook":
		if !s.directWriteLocked() {
			return nil, apperrors.NewApplicationError(mappings.AgentDirectWriteForbiddenError, nil)
		}
		parent, name, err := notebookArguments(input)
		if err != nil {
			return nil, err
		}
		if err := s.checkNotebookLocked(lib, parent, name); err != nil {
			return nil, err
		}
		book, err := s.createNotebookLocked(parent, name)
		if err != nil {
			return nil, err
		}
		s.recordLocked(client.Client.Name, "write", "", sessionID)
		wrote = s.onLibrary
		return map[string]any{"id": book.ID, "notebookId": book.ID, "status": "saved", "notebook": NotebookOutputData{ID: book.ID, Name: book.Name, ParentID: book.ParentID}}, nil
	case "create_note", "update_note", "move_note", "trash_note", "set_note_tags", "set_note_status":
		if !s.directWriteLocked() {
			return nil, apperrors.NewApplicationError(mappings.AgentDirectWriteForbiddenError, nil)
		}
		result, err := s.directWriteTool(lib, client, tool, input)
		if err != nil {
			return nil, err
		}
		s.recordLocked(client.Client.Name, "write", directNoteID(result), sessionID)
		wrote = s.onLibrary
		return result, nil
	case "propose_create_note", "propose_patch_note", "propose_set_note_status", "propose_set_task_checked", "propose_create_notebook":
		if !s.writes {
			return nil, apperrors.NewApplicationError(mappings.AgentAccessLockedError, nil)
		}
		if len(s.pending) >= maxPending {
			return nil, apperrors.NewApplicationError(mappings.AgentQueueConflictError, nil)
		}
		proposal, err := s.propose(lib, client, tool, input)
		if err != nil {
			return nil, err
		}
		proposal.ID = uuid.NewString()
		proposal.Name = client.Client.Name
		proposal.SessionID = sessionID
		proposal.CreatedAt = s.now().UnixMilli()
		s.pending[proposal.ID] = proposal
		s.proposedLocked()
		s.recordLocked(client.Client.Name, "proposed", proposal.NoteID, sessionID)
		return map[string]any{"proposalId": proposal.ID, "status": "pending", "message": "The user must review and accept this proposal in Dotnote. Nothing was changed."}, nil
	default:
		return nil, apperrors.NewApplicationError(mappings.AgentToolInvalidError, nil)
	}
}

func clean(v any) string {
	s, _ := v.(string)
	out := []rune{}
	for _, r := range s {
		if r >= 32 && r != 127 && len(out) < 60 {
			out = append(out, r)
		}
	}
	return strings.TrimSpace(string(out))
}

func number(v any) (int, bool) {
	switch n := v.(type) {
	case int:
		return n, true
	case int64:
		return int(n), true
	case float64:
		if n == float64(int(n)) {
			return int(n), true
		}
	}
	return 0, false
}
