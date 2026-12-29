package bridge

import (
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"

	"dotnote/internal/usecases/foldersync/engine"
)

const maxBooks = 100

const maxOutcomes = 100

type FolderLinker interface {
	CheckLink(engine.LinkRequest) (engine.LinkPreview, error)
	Link(engine.LinkRequest, engine.LinkCommit) (engine.LinkResult, error)
	LinkedNotebooks() []string
	Binding(notebookID string) (engine.Binding, bool)
	Available(folder string) bool
	CheckRelink(engine.RelinkRequest) (engine.RelinkPreview, error)
	Relink(engine.RelinkRequest, engine.LinkCommit) (engine.LinkResult, error)
}

type FolderLink struct {
	engine.LinkPreview
	Name   string                `json:"name"`
	Relink *engine.RelinkPreview `json:"relink,omitempty"`
}

type outcome struct {
	sessionID  string
	status     string
	noteID     string
	notebookID string
	imported   int
	conflicts  int
	message    string
}

func (s *Service) SetFolderLinker(linker FolderLinker) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.linker = linker
}

func (s *Service) folderLinker() FolderLinker {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.linker
}

func (p *Proposal) relinkRequest() engine.RelinkRequest {
	return engine.RelinkRequest{NotebookID: p.NotebookID, Folder: p.Link.Folder, Restricted: true}
}

func relinkDetails(preview engine.RelinkPreview) *FolderLink {
	return &FolderLink{LinkPreview: engine.LinkPreview{Folder: preview.Folder, Subfolders: preview.Subfolders}, Relink: &preview}
}

func (p *Proposal) linkRequest() engine.LinkRequest {
	return engine.LinkRequest{Folder: p.Link.Folder, NotebookID: p.NotebookID, Name: p.Link.Name}
}

func (s *Service) Approve(id string) (engine.LinkResult, error) {
	s.mu.Lock()
	p := s.pending[id]
	if p != nil && p.Kind == notebookProposal {
		result, err := s.approveNotebookLocked(p)
		listener := s.onLibrary
		s.mu.Unlock()
		if err == nil && listener != nil {
			listener()
		}
		return result, err
	}
	if p == nil || p.Link == nil || !s.writes || !s.scope[p.NotebookID] || s.linker == nil {
		s.mu.Unlock()
		return engine.LinkResult{}, apperrors.NewApplicationError(mappings.AgentProposalNotFoundError, nil)
	}
	if p.Busy {
		s.mu.Unlock()
		return engine.LinkResult{}, apperrors.NewApplicationError(mappings.AgentProposalConflictError, nil)
	}
	p.Busy = true
	linker := s.linker
	s.mu.Unlock()
	commit := func(created []string) (func(), error) { return s.grant(p, created) }
	var result engine.LinkResult
	var err error
	if p.Kind == "relink" {
		result, err = linker.Relink(p.relinkRequest(), commit)
	} else {
		result, err = linker.Link(p.linkRequest(), commit)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.pending[id] == p {
		delete(s.pending, id)
	}
	done := outcome{sessionID: p.SessionID, status: "approved", notebookID: result.NotebookID, imported: result.Imported, conflicts: result.Conflicts}
	if err != nil {
		done = outcome{sessionID: p.SessionID, status: "failed", message: "The folder could not be linked. The user saw why in Dotnote; nothing was changed."}
	}
	s.rememberLocked(id, done)
	s.recordLocked(p.Name, map[bool]string{true: "accepted", false: "failed"}[err == nil], "", p.SessionID)
	return result, err
}
