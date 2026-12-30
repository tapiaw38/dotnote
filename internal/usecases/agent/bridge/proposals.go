package bridge

import (
	"dotnote/internal/domain"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"dotnote/internal/usecases/agent/core"
)

const maxPending = 30

type ProposalOrigin struct {
	Client  string `json:"client"`
	Project string `json:"project"`
	Branch  string `json:"branch"`
	Commit  string `json:"commit"`
	At      int64  `json:"at"`
}

func proposalOrigin(origin *domain.NoteOrigin) *ProposalOrigin {
	if origin == nil {
		return nil
	}
	return &ProposalOrigin{Client: origin.Client, Project: origin.Project, Branch: origin.Branch, Commit: origin.Commit, At: origin.At}
}

func domainOrigin(origin *ProposalOrigin) *domain.NoteOrigin {
	if origin == nil {
		return nil
	}
	return &domain.NoteOrigin{Client: origin.Client, Project: origin.Project, Branch: origin.Branch, Commit: origin.Commit, At: origin.At}
}

type Proposal struct {
	ID         string          `json:"id"`
	NotebookID string          `json:"notebookId"`
	NoteID     string          `json:"noteId,omitempty"`
	Title      string          `json:"title"`
	Kind       string          `json:"kind"`
	Before     string          `json:"before"`
	After      string          `json:"after"`
	TemplateID string          `json:"templateId,omitempty"`
	Expected   *NoteSnapshot   `json:"expected,omitempty"`
	Name       string          `json:"name"`
	SessionID  string          `json:"sessionId"`
	CreatedAt  int64           `json:"createdAt"`
	Busy       bool            `json:"busy"`
	Link       *FolderLink     `json:"link,omitempty"`
	Linked     bool            `json:"linked,omitempty"`
	Origin     *ProposalOrigin `json:"origin,omitempty"`
}

func (s *Service) propose(lib *domain.Library, c *session, tool string, input map[string]any) (*Proposal, error) {
	if tool == "propose_create_notebook" {
		parent, name, err := notebookArguments(input)
		if err != nil {
			return nil, err
		}
		if err := s.checkNotebookLocked(lib, parent, name); err != nil {
			return nil, err
		}
		return &Proposal{NotebookID: parent, Title: name, Kind: notebookProposal}, nil
	}
	if tool == "propose_create_note" {
		note, err := s.newNoteLocked(lib, input)
		if err != nil {
			return nil, err
		}
		return &Proposal{NotebookID: note.notebookID, Title: note.title, Kind: "create", After: note.body, TemplateID: note.templateID}, nil
	}
	note, read, err := s.noteToChangeLocked(lib, c, input, mappings.AgentProposalVersionConflictError)
	if err != nil {
		return nil, err
	}
	base := &Proposal{NotebookID: *note.NotebookID, NoteID: note.ID, Title: note.Title, Expected: &read}
	switch tool {
	case "propose_patch_note":
		raw, _ := input["edits"].([]any)
		edits := []core.Edit{}
		for _, v := range raw {
			m, _ := v.(map[string]any)
			old, o := m["oldText"].(string)
			next, n := m["newText"].(string)
			if !o || !n {
				return nil, core.ErrReplacement
			}
			edits = append(edits, core.Edit{OldText: old, NewText: next})
		}
		after, err := core.ExactPatch(note.Body, edits)
		if err != nil {
			return nil, err
		}
		base.Kind = "patch"
		base.Before = note.Body
		base.After = after
	case "propose_set_note_status":
		status, _ := input["status"].(string)
		if !domain.NoteStatus(status).Valid() {
			return nil, apperrors.NewApplicationError(mappings.NoteStatusInvalidError, nil).WithMessage("Invalid note status.")
		}
		if string(note.Status) == status {
			return nil, apperrors.NewApplicationError(mappings.AgentSameStatusConflictError, nil)
		}
		base.Kind = "status"
		base.Before = string(note.Status)
		base.After = status
	case "propose_set_task_checked":
		line, ok := number(input["line"])
		checked, cok := input["checked"].(bool)
		if !ok || !cok {
			return nil, core.ErrTaskArguments
		}
		after, err := core.SetTaskChecked(note.Body, line, checked)
		if err != nil {
			return nil, err
		}
		base.Kind = "patch"
		base.Before = note.Body
		base.After = after
	default:
		return nil, apperrors.NewApplicationError(mappings.AgentProposalToolInvalidError, nil)
	}
	return base, nil
}

func (s *Service) Review(id string) (Proposal, error) {
	s.mu.Lock()
	p := s.pending[id]
	if p == nil || !s.writes || !s.scope[p.NotebookID] {
		s.mu.Unlock()
		return Proposal{}, apperrors.NewApplicationError(mappings.AgentProposalNotFoundError, nil)
	}
	copy := *p
	s.mu.Unlock()
	if copy.Link != nil {
		return s.reviewLink(copy)
	}
	if copy.Kind == notebookProposal {
		return s.reviewNotebook(copy)
	}
	return copy, nil
}
