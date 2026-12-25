package markdown

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
)

//go:generate mockgen -source=render.go -destination=mocks/render_mock.go -package=mocks

type (
	RenderUsecase interface {
		Execute(context.Context, RenderInput) (*RenderOutput, apperrors.ApplicationError)
	}

	renderUsecase struct {
		contextFactory appcontext.Factory
	}

	RenderInput struct {
		Source string
	}

	RenderOutput struct {
		Data string `json:"data"`
	}
)

func NewRenderUsecase(contextFactory appcontext.Factory) RenderUsecase {
	return &renderUsecase{contextFactory: contextFactory}
}

func (u *renderUsecase) Execute(ctx context.Context, input RenderInput) (*RenderOutput, apperrors.ApplicationError) {
	return &RenderOutput{Data: u.contextFactory().Integrations.Renderer.Render(input.Source)}, nil
}
