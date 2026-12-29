package bridge

import (
	"strings"

	"dotnote/internal/domain"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

type NotebookOutputData struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	ParentID *string `json:"parentId"`
}

type toolCall struct {
	sessionID string
	tool      string
	input     map[string]any
	client    *session
	lib       *domain.Library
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
	client, err := s.sessionLocked(sessionID)
	if err != nil {
		return nil, err
	}
	call := toolCall{sessionID: sessionID, tool: tool, input: input, client: client}
	if tool == "hello" {
		return s.helloLocked(call)
	}
	if client.Client.Name == "" {
		return nil, apperrors.NewApplicationError(mappings.AgentSessionInvalidError, nil)
	}
	switch tool {
	case "capabilities":
		return map[string]any{"directWrite": s.directWriteLocked()}, nil
	case "list_templates":
		return s.listTemplatesLocked()
	case "proposal_status":
		return s.proposalStatusLocked(sessionID, input)
	}
	call.lib, err = s.library.Load()
	if err != nil {
		return nil, err
	}
	switch tool {
	case "list_notebooks":
		return s.listNotebooksLocked(call.lib, bound), nil
	case "search_notes":
		return s.searchNotesLocked(call)
	case "read_note":
		return s.readNoteLocked(call)
	case "read_attachment":
		return s.readAttachmentToolLocked(call)
	case "add_attachment", "create_notebook", "create_note", "update_note", "move_note", "trash_note", "set_note_tags", "set_note_status":
		result, err := s.writeToolLocked(call)
		if err == nil {
			wrote = s.onLibrary
		}
		return result, err
	case "propose_create_note", "propose_patch_note", "propose_set_note_status", "propose_set_task_checked", "propose_create_notebook":
		return s.proposeToolLocked(call)
	default:
		return nil, apperrors.NewApplicationError(mappings.AgentToolInvalidError, nil)
	}
}

func (s *Service) sessionLocked(sessionID string) (*session, error) {
	if !s.enabledLocked() {
		return nil, apperrors.NewApplicationError(mappings.AgentAccessForbiddenError, nil)
	}
	client := s.sessions[sessionID]
	if client == nil {
		return nil, apperrors.NewApplicationError(mappings.AgentSessionInvalidError, nil)
	}
	return client, nil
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
