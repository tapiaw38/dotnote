package aiassistant

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

//go:generate mockgen -source=test_provider.go -destination=mocks/test_provider_mock.go -package=mocks

type (
	TestProviderUsecase interface {
		Execute(context.Context, TestProviderInput) (*TestProviderOutput, apperrors.ApplicationError)
	}

	testProviderUsecase struct {
		contextFactory appcontext.Factory
	}

	TestProviderInput struct {
		ProviderID string
	}

	TestProviderOutput struct{}
)

func NewTestProviderUsecase(contextFactory appcontext.Factory) TestProviderUsecase {
	return &testProviderUsecase{contextFactory: contextFactory}
}

func (u *testProviderUsecase) Execute(ctx context.Context, input TestProviderInput) (*TestProviderOutput, apperrors.ApplicationError) {
	if err := u.contextFactory().AI.Test(ctx, input.ProviderID); err != nil {
		return nil, apperrors.Wrap(mappings.AIUnexpectedError, err)
	}
	return &TestProviderOutput{}, nil
}
