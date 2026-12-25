package htmlexport

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
)

//go:generate mockgen -source=render_page_html.go -destination=mocks/render_page_html_mock.go -package=mocks

type (
	RenderPageHTMLUsecase interface {
		Execute(context.Context, RenderPageHTMLInput) (*RenderPageHTMLOutput, apperrors.ApplicationError)
	}

	renderPageHTMLUsecase struct {
		contextFactory appcontext.Factory
	}

	RenderPageHTMLInput struct {
		Page  Page
		Pages []Page
	}

	RenderPageHTMLOutput struct {
		Data string `json:"data"`
	}
)

func NewRenderPageHTMLUsecase(contextFactory appcontext.Factory) RenderPageHTMLUsecase {
	return &renderPageHTMLUsecase{contextFactory: contextFactory}
}

func (u *renderPageHTMLUsecase) Execute(ctx context.Context, input RenderPageHTMLInput) (*RenderPageHTMLOutput, apperrors.ApplicationError) {
	rendered, err := render(u.contextFactory(), input.Page, input.Pages)
	if err != nil {
		return nil, err
	}
	return &RenderPageHTMLOutput{Data: rendered}, nil
}
