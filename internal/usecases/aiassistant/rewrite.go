package aiassistant

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"dotnote/internal/usecases/aiassistant/engine"
)

//go:generate mockgen -source=rewrite.go -destination=mocks/rewrite_mock.go -package=mocks

type (
	RewriteUsecase interface {
		Execute(context.Context, RewriteInput) (*RewriteOutput, apperrors.ApplicationError)
	}

	rewriteUsecase struct {
		contextFactory appcontext.Factory
	}

	RewriteInput struct {
		Provider    string
		Instruction string
		Selection   string
	}

	RewriteOutput struct {
		Data string `json:"data"`
	}
)

func NewRewriteUsecase(contextFactory appcontext.Factory) RewriteUsecase {
	return &rewriteUsecase{contextFactory: contextFactory}
}

func (u *rewriteUsecase) Execute(ctx context.Context, input RewriteInput) (*RewriteOutput, apperrors.ApplicationError) {
	text, err := u.contextFactory().AI.Rewrite(ctx, engine.RewriteInput(input))
	if err != nil {
		return nil, apperrors.Wrap(mappings.AIUnexpectedError, err)
	}
	return &RewriteOutput{Data: text}, nil
}
