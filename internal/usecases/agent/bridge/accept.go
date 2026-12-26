package bridge

import (
	"time"

	"dotnote/internal/domain"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"dotnote/internal/platform/utils"

	"github.com/google/uuid"
)

func (s *Service) Accept(id string) (domain.Note, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p := s.pending[id]
	if p == nil || !s.writes || !s.scope[p.NotebookID] {
		return domain.Note{}, apperrors.NewApplicationError(mappings.AgentProposalNotFoundError, nil)
	}
	if p.Link != nil {
		return domain.Note{}, apperrors.NewApplicationError(mappings.AgentLinkReviewInvalidError, nil)
	}
	var saved domain.Note
	err := s.library.Update(func(current *domain.Library) error {
		next, noteID, err := PrepareEdit(current, *p, s.now().UnixMilli(), uuid.NewString)
		if err != nil {
			return err
		}
		note := next.NoteByID(noteID)
		note.AgentUnread = utils.Pointer(true)
		saved = note.Clone()
		*current = *next
		return nil
	})
	if err != nil {
		return domain.Note{}, err
	}
	s.closeLocked(p, outcome{status: "approved", noteID: saved.ID}, "accepted")
	return saved, nil
}

func (s *Service) Reject(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	p := s.pending[id]
	if p == nil {
		return nil
	}
	if p.Busy {
		return apperrors.NewApplicationError(mappings.AgentProposalConflictError, nil)
	}
	s.closeLocked(p, outcome{status: "rejected", noteID: p.NoteID}, "rejected")
	return nil
}

func (s *Service) closeLocked(p *Proposal, done outcome, activity string) {
	delete(s.pending, p.ID)
	done.sessionID = p.SessionID
	s.rememberLocked(p.ID, done)
	s.recordLocked(p.Name, activity, done.noteID, p.SessionID)
}

func PrepareEdit(library *domain.Library, proposal Proposal, now int64, makeID func() string) (*domain.Library, string, error) {
	next := library.Clone()
	bookExists := false
	for _, book := range next.Notebooks {
		if book.ID == proposal.NotebookID {
			bookExists = true
			break
		}
	}
	if !bookExists {
		return nil, "", apperrors.NewApplicationError(mappings.AgentNotebookNotFoundError, nil)
	}
	if proposal.Kind == "create" {
		id := makeID()
		created := float64(now)
		note := domain.Note{ID: id, NotebookID: &proposal.NotebookID, Title: proposal.Title, Body: proposal.After, Status: domain.NoteStatusActive, Tags: []string{}, CreatedAt: &created, UpdatedAt: created}
		if proposal.TemplateID != "" {
			note.SourceTemplateID = &proposal.TemplateID
		}
		next.Notes = append([]domain.Note{note}, next.Notes...)
		return next, id, nil
	}
	if (proposal.Kind != "patch" && proposal.Kind != "status") || proposal.Expected == nil {
		return nil, "", apperrors.NewApplicationError(mappings.AgentProposalKindInvalidError, nil)
	}
	for i := range next.Notes {
		note := &next.Notes[i]
		if note.ID != proposal.Expected.ID || note.DeletedAt != nil {
			continue
		}
		if !sameSnapshot(*proposal.Expected, note) {
			return nil, "", apperrors.NewApplicationError(mappings.AgentProposalOutdatedConflictError, nil)
		}
		if proposal.Kind == "status" {
			if !domain.NoteStatus(proposal.After).Valid() {
				return nil, "", apperrors.NewApplicationError(mappings.NoteStatusInvalidError, nil).WithMessage("Invalid note status.")
			}
			note.Status = domain.NoteStatus(proposal.After)
		} else {
			RememberRevision(note, now, true)
			note.Body = proposal.After
		}
		if note.CreatedAt == nil {
			created := note.UpdatedAt
			note.CreatedAt = &created
		}
		note.UpdatedAt = float64(now)
		return next, note.ID, nil
	}
	return nil, "", apperrors.NewApplicationError(mappings.AgentProposalOutdatedConflictError, nil)
}

func RememberRevision(note *domain.Note, now int64, force bool) bool {
	if len(note.Revisions) > 0 {
		last := note.Revisions[0]
		if last.Title == note.Title && last.Body == note.Body || !force && float64(now)-last.SavedAt < float64(2*time.Minute/time.Millisecond) {
			return false
		}
	}
	note.Revisions = append([]domain.Revision{{Title: note.Title, Body: note.Body, UpdatedAt: note.UpdatedAt, SavedAt: float64(now)}}, note.Revisions...)
	if len(note.Revisions) > domain.RevisionLimit {
		note.Revisions = note.Revisions[:domain.RevisionLimit]
	}
	return true
}
