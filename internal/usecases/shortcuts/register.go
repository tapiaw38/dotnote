package shortcuts

import (
	"context"
	"time"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

const registrationTimeout = 8 * time.Second

//go:generate mockgen -source=register.go -destination=mocks/register_mock.go -package=mocks

type (
	RegisterUsecase interface {
		Execute(context.Context, RegisterInput) (*RegisterOutput, apperrors.ApplicationError)
	}

	registerUsecase struct {
		contextFactory appcontext.Factory
	}

	RegisterInput struct {
		ShowHide  string
		QuickNote string
	}

	RegisterOutput struct {
		Data StatusOutputData `json:"data"`
	}
)

func NewRegisterUsecase(contextFactory appcontext.Factory) RegisterUsecase {
	return &registerUsecase{contextFactory: contextFactory}
}

func (u *registerUsecase) Execute(ctx context.Context, input RegisterInput) (*RegisterOutput, apperrors.ApplicationError) {
	ctx, cancel := context.WithTimeout(ctx, registrationTimeout)
	defer cancel()
	status, err := u.contextFactory().Integrations.Shortcuts.Register(ctx, input.ShowHide, input.QuickNote)
	if err != nil {
		return nil, apperrors.Wrap(mappings.ShortcutRegisterError, err)
	}
	return &RegisterOutput{Data: toStatusOutputData(status)}, nil
}
