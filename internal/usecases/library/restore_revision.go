package library

import (
	"context"
	"time"

	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

//go:generate mockgen -source=restore_revision.go -destination=mocks/restore_revision_mock.go -package=mocks

type (
	RestoreRevisionUsecase interface {
		Execute(context.Context, RestoreRevisionInput) (*RestoreRevisionOutput, apperrors.ApplicationError)
	}

	restoreRevisionUsecase struct {
		contextFactory appcontext.Factory
	}

	RestoreRevisionInput struct {
		NoteID string
		Index  int
	}

	RestoreRevisionOutput struct{}
)

func NewRestoreRevisionUsecase(contextFactory appcontext.Factory) RestoreRevisionUsecase {
	return &restoreRevisionUsecase{contextFactory: contextFactory}
}

func (u *restoreRevisionUsecase) Execute(ctx context.Context, input RestoreRevisionInput) (*RestoreRevisionOutput, apperrors.ApplicationError) {
	_, err := mutateNote(ctx, u.contextFactory(), input.NoteID, func(note *domain.Note, now time.Time) apperrors.ApplicationError {
		if input.Index < 0 || input.Index >= len(note.Revisions) {
			return apperrors.NewApplicationError(mappings.RevisionGetNotFoundError, nil)
		}
		revision := note.Revisions[input.Index]
		note.Remember(millis(now))
		note.Title, note.Body, note.UpdatedAt = revision.Title, revision.Body, revision.UpdatedAt
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &RestoreRevisionOutput{}, nil
}
