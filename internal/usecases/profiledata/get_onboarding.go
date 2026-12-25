package profiledata

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
)

//go:generate mockgen -source=get_onboarding.go -destination=mocks/get_onboarding_mock.go -package=mocks

type (
	GetOnboardingUsecase interface {
		Execute(context.Context, GetOnboardingInput) (*GetOnboardingOutput, apperrors.ApplicationError)
	}

	getOnboardingUsecase struct {
		contextFactory appcontext.Factory
	}

	GetOnboardingInput struct{}

	GetOnboardingOutput struct {
		Data OnboardingOutputData `json:"data"`
	}
)

func NewGetOnboardingUsecase(contextFactory appcontext.Factory) GetOnboardingUsecase {
	return &getOnboardingUsecase{contextFactory: contextFactory}
}

func (u *getOnboardingUsecase) Execute(ctx context.Context, input GetOnboardingInput) (*GetOnboardingOutput, apperrors.ApplicationError) {
	state, err := readOnboarding(u.contextFactory())
	if err != nil {
		return nil, err
	}
	return &GetOnboardingOutput{Data: state}, nil
}
