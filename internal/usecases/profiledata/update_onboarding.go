package profiledata

import (
	"context"
	"encoding/json"
	"slices"

	"dotnote/internal/adapters/datasources/profilefiles"
	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

//go:generate mockgen -source=update_onboarding.go -destination=mocks/update_onboarding_mock.go -package=mocks

type (
	UpdateOnboardingUsecase interface {
		Execute(context.Context, UpdateOnboardingInput) (*UpdateOnboardingOutput, apperrors.ApplicationError)
	}

	updateOnboardingUsecase struct {
		contextFactory appcontext.Factory
	}

	UpdateOnboardingInput struct {
		Hidden   *bool
		Complete string
	}

	UpdateOnboardingOutput struct {
		Data OnboardingOutputData `json:"data"`
	}
)

func NewUpdateOnboardingUsecase(contextFactory appcontext.Factory) UpdateOnboardingUsecase {
	return &updateOnboardingUsecase{contextFactory: contextFactory}
}

func (u *updateOnboardingUsecase) Execute(ctx context.Context, input UpdateOnboardingInput) (*UpdateOnboardingOutput, apperrors.ApplicationError) {
	app := u.contextFactory()
	state, appErr := readOnboarding(app)
	if appErr != nil {
		return nil, appErr
	}
	if input.Hidden != nil {
		state.Hidden = *input.Hidden
	}
	if validOnboardingStep(input.Complete) && !slices.Contains(state.Completed, input.Complete) {
		state.Completed = append(state.Completed, input.Complete)
	}
	data, err := json.Marshal(state)
	if err != nil {
		return nil, apperrors.NewApplicationError(mappings.ProfileDocumentWriteError, err)
	}
	if err := app.Repositories.Profile.Write(profilefiles.OnboardingDocument, data); err != nil {
		return nil, apperrors.NewApplicationError(mappings.ProfileDocumentWriteError, err)
	}
	return &UpdateOnboardingOutput{Data: state}, nil
}
