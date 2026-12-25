package markdown

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
)

//go:generate mockgen -source=outline.go -destination=mocks/outline_mock.go -package=mocks

type (
	OutlineUsecase interface {
		Execute(context.Context, OutlineInput) (*OutlineOutput, apperrors.ApplicationError)
	}

	outlineUsecase struct {
		contextFactory appcontext.Factory
	}

	OutlineInput struct {
		Source string
	}

	OutlineOutput struct {
		Data []HeadingOutputData `json:"data"`
	}
)

func NewOutlineUsecase(contextFactory appcontext.Factory) OutlineUsecase {
	return &outlineUsecase{contextFactory: contextFactory}
}

func (u *outlineUsecase) Execute(ctx context.Context, input OutlineInput) (*OutlineOutput, apperrors.ApplicationError) {
	return &OutlineOutput{Data: toHeadingOutputDataList(u.contextFactory().Integrations.Renderer.Outline(input.Source))}, nil
}
