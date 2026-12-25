package library

import (
	"context"

	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"dotnote/internal/platform/utils"
)

//go:generate mockgen -source=mark_note_agent_unread.go -destination=mocks/mark_note_agent_unread_mock.go -package=mocks

type (
	MarkNoteAgentUnreadUsecase interface {
		Execute(context.Context, MarkNoteAgentUnreadInput) (*MarkNoteAgentUnreadOutput, apperrors.ApplicationError)
	}

	markNoteAgentUnreadUsecase struct {
		contextFactory appcontext.Factory
	}

	MarkNoteAgentUnreadInput struct {
		NoteID string
		Unread bool
	}

	MarkNoteAgentUnreadOutput struct {
		Data NoteOutputData `json:"data"`
	}
)

func NewMarkNoteAgentUnreadUsecase(contextFactory appcontext.Factory) MarkNoteAgentUnreadUsecase {
	return &markNoteAgentUnreadUsecase{contextFactory: contextFactory}
}

func (u *markNoteAgentUnreadUsecase) Execute(ctx context.Context, input MarkNoteAgentUnreadInput) (*MarkNoteAgentUnreadOutput, apperrors.ApplicationError) {
	var saved domain.Note
	err := updateLibrary(ctx, u.contextFactory(), mappings.NoteUpdateSaveError, func(lib *domain.Library) apperrors.ApplicationError {
		note, err := findNote(lib, input.NoteID)
		if err != nil {
			return err
		}
		note.AgentUnread = nil
		if input.Unread {
			note.AgentUnread = utils.Pointer(true)
		}
		saved = note.Clone()
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &MarkNoteAgentUnreadOutput{Data: toNoteOutputData(saved)}, nil
}
