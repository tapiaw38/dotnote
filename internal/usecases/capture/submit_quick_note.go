package capture

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

//go:generate mockgen -source=submit_quick_note.go -destination=mocks/submit_quick_note_mock.go -package=mocks

type (
	SubmitQuickNoteUsecase interface {
		Execute(context.Context, SubmitQuickNoteInput) (*SubmitQuickNoteOutput, apperrors.ApplicationError)
	}

	submitQuickNoteUsecase struct {
		contextFactory appcontext.Factory
	}

	SubmitQuickNoteInput struct {
		Title string
		Body  string
	}

	SubmitQuickNoteOutput struct {
		Data QuickNoteOutputData `json:"data"`
	}
)

func NewSubmitQuickNoteUsecase(contextFactory appcontext.Factory) SubmitQuickNoteUsecase {
	return &submitQuickNoteUsecase{contextFactory: contextFactory}
}

func (u *submitQuickNoteUsecase) Execute(ctx context.Context, input SubmitQuickNoteInput) (*SubmitQuickNoteOutput, apperrors.ApplicationError) {
	result, err := u.contextFactory().Integrations.Capture.Save(ctx, input.Title, input.Body)
	if err != nil {
		return nil, apperrors.Wrap(mappings.CaptureRejectedError, err)
	}
	return &SubmitQuickNoteOutput{Data: QuickNoteOutputData(result)}, nil
}
