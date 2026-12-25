package markdown

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
)

//go:generate mockgen -source=render_note.go -destination=mocks/render_note_mock.go -package=mocks

type (
	RenderNoteUsecase interface {
		Execute(context.Context, RenderNoteInput) (*RenderNoteOutput, apperrors.ApplicationError)
	}

	renderNoteUsecase struct {
		contextFactory appcontext.Factory
	}

	RenderNoteInput struct {
		NoteID string
		Source string
	}

	RenderNoteOutput struct {
		Data string `json:"data"`
	}
)

func NewRenderNoteUsecase(contextFactory appcontext.Factory) RenderNoteUsecase {
	return &renderNoteUsecase{contextFactory: contextFactory}
}

func (u *renderNoteUsecase) Execute(ctx context.Context, input RenderNoteInput) (*RenderNoteOutput, apperrors.ApplicationError) {
	app := u.contextFactory()
	return &RenderNoteOutput{Data: app.Integrations.Renderer.RenderPreview(input.Source, linkedImageResolver(app, input.NoteID))}, nil
}
