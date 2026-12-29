package bridge

import (
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"slices"
	"strings"

	"dotnote/internal/domain"
	"dotnote/internal/usecases/foldersync/engine"

	"github.com/google/uuid"
)

func (s *Service) mayPropose(sessionID, notebookID string) (*session, error) {
	if !s.enabledLocked() {
		return nil, apperrors.NewApplicationError(mappings.AgentAccessForbiddenError, nil)
	}
	client := s.sessions[sessionID]
	if client == nil || client.Client.Name == "" {
		return nil, apperrors.NewApplicationError(mappings.AgentSessionInvalidError, nil)
	}
	if !s.writes {
		return nil, apperrors.NewApplicationError(mappings.AgentAccessLockedError, nil)
	}
	if !s.scope[notebookID] {
		return nil, apperrors.NewApplicationError(mappings.AgentScopeNotFoundError, nil)
	}
	if len(s.pending) >= maxPending {
		return nil, apperrors.NewApplicationError(mappings.AgentQueueConflictError, nil)
	}
	return client, nil
}

var errUnsharedInside = apperrors.NewApplicationError(mappings.AgentUnsharedForbiddenError, nil)

func (s *Service) hidesUnshared(lib *domain.Library, target string, created []string) bool {
	parent := map[string]*string{}
	for _, book := range lib.Notebooks {
		parent[book.ID] = book.ParentID
	}
	for _, book := range lib.Notebooks {
		if s.scope[book.ID] || slices.Contains(created, book.ID) {
			continue
		}
		seen := map[string]bool{}
		for id := book.ParentID; id != nil && !seen[*id]; id = parent[*id] {
			if *id == target {
				return true
			}
			seen[*id] = true
		}
	}
	return false
}

func (s *Service) proposeLink(sessionID string, input map[string]any) (any, error) {
	folder, _ := input["folder"].(string)
	notebook, _ := input["notebookId"].(string)
	parent, _ := input["parentNotebookId"].(string)
	name, _ := input["name"].(string)
	name = strings.TrimSpace(name)
	if folder == "" || len(folder) > 4096 || (notebook == "") == (parent == "") || (parent != "") != (name != "") {
		return nil, apperrors.NewApplicationError(mappings.AgentLinkArgumentsInvalidError, nil)
	}
	target := notebook + parent
	s.mu.Lock()
	_, err := s.mayPropose(sessionID, target)
	linker := s.linker
	s.mu.Unlock()
	if err != nil {
		return nil, err
	}
	if linker == nil {
		return nil, apperrors.NewApplicationError(mappings.AgentFolderSyncInternalError, nil)
	}
	kind, details := "link", (*FolderLink)(nil)
	if current, linked := linker.Binding(target); linked && name == "" && !linker.Available(current.Folder) {
		preview, err := linker.CheckRelink(engine.RelinkRequest{NotebookID: target, Folder: folder, Restricted: true})
		if err != nil {
			return nil, err
		}
		kind, details = "relink", relinkDetails(preview)
	} else {
		preview, err := linker.CheckLink(engine.LinkRequest{Folder: folder, NotebookID: target, Name: name})
		if err != nil {
			return nil, err
		}
		details = &FolderLink{LinkPreview: preview, Name: name}
	}
	lib, err := s.library.Load()
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	client, err := s.mayPropose(sessionID, target)
	if err != nil {
		return nil, err
	}
	if name == "" && s.hidesUnshared(lib, target, nil) {
		return nil, errUnsharedInside
	}
	for _, other := range s.pending {
		if other.Link != nil && (other.Link.Folder == details.Folder || other.NotebookID == target && other.Link.Name == name) {
			return nil, apperrors.NewApplicationError(mappings.AgentLinkConflictError, nil)
		}
	}
	title := name
	if book := lib.NotebookByID(target); title == "" && book != nil {
		title = book.Name
	}
	p := &Proposal{ID: uuid.NewString(), Kind: kind, NotebookID: target, Title: title, Link: details, Name: client.Client.Name, SessionID: sessionID, CreatedAt: s.now().UnixMilli()}
	s.pending[p.ID] = p
	s.proposedLocked()
	s.recordLocked(client.Client.Name, "proposed", "", sessionID)
	result := map[string]any{"proposalId": p.ID, "status": "pending", "kind": kind, "folder": details.Folder, "files": details.Files, "message": "The user must approve this folder link in Dotnote. Nothing was linked. Check it with proposal_status."}
	if moved := details.Relink; moved != nil {
		delete(result, "files")
		result["known"], result["matched"], result["conflicts"] = moved.Known, moved.Matched, moved.Conflicts
		result["message"] = "The user must approve moving this folder link in Dotnote. Nothing changed yet. Check it with proposal_status."
	}
	return result, nil
}

func (s *Service) reviewLink(p Proposal) (Proposal, error) {
	linker := s.folderLinker()
	if p.Kind == "relink" {
		preview, err := linker.CheckRelink(p.relinkRequest())
		if err != nil {
			return Proposal{}, err
		}
		if preview.Folder != p.Link.Folder {
			return Proposal{}, apperrors.NewApplicationError(mappings.AgentFolderConflictError, nil)
		}
		p.Link = relinkDetails(preview)
		return p, nil
	}
	preview, err := linker.CheckLink(p.linkRequest())
	if err != nil {
		return Proposal{}, err
	}
	if preview.Folder != p.Link.Folder {
		return Proposal{}, apperrors.NewApplicationError(mappings.AgentFolderConflictError, nil)
	}
	p.Link = &FolderLink{LinkPreview: preview, Name: p.Link.Name}
	return p, nil
}

func (s *Service) proposalStatusLocked(sessionID string, input map[string]any) (any, error) {
	id, _ := input["proposalId"].(string)
	if p := s.pending[id]; p != nil && p.SessionID == sessionID {
		status := "pending"
		if p.Busy {
			status = "applying"
		} else if !s.writes || !s.scope[p.NotebookID] {
			status = "unavailable"
		}
		return map[string]any{"proposalId": id, "status": status}, nil
	}
	done, ok := s.outcomes[id]
	if !ok || done.sessionID != sessionID {
		return nil, apperrors.NewApplicationError(mappings.AgentSessionProposalNotFoundError, nil)
	}
	result := map[string]any{"proposalId": id, "status": done.status}
	if done.noteID != "" && done.status == "approved" {
		result["noteId"] = done.noteID
	}
	if done.notebookID != "" {
		result["notebookId"], result["imported"], result["conflicts"] = done.notebookID, done.imported, done.conflicts
	}
	if done.message != "" {
		result["message"] = done.message
	}
	return result, nil
}

func (s *Service) linkedLocked(lib *domain.Library, bound []string) []string {
	parent := map[string]*string{}
	for _, book := range lib.Notebooks {
		parent[book.ID] = book.ParentID
	}
	linked := []string{}
	for _, book := range lib.Notebooks {
		if !s.scope[book.ID] {
			continue
		}
		seen := map[string]bool{}
		for id := &book.ID; id != nil && !seen[*id]; id = parent[*id] {
			seen[*id] = true
			if slices.Contains(bound, *id) {
				linked = append(linked, book.ID)
				break
			}
		}
	}
	return linked
}
