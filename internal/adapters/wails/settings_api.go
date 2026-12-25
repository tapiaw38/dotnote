package wailsadapter

import (
	"context"

	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/usecases/profiledata"
)

type (
	SettingsAPI struct {
		usecases profiledata.Usecases
		access   *profileAccess
	}

	UIStateAPI struct {
		usecases profiledata.Usecases
		access   *profileAccess
	}

	UpdateWorkspaceSettingsRequest struct {
		Patch map[string]any `json:"patch"`
	}

	UpdateOnboardingRequest struct {
		Hidden   *bool  `json:"hidden"`
		Complete string `json:"complete"`
	}

	UpdateUIStateRequest struct {
		Patch map[string]any `json:"patch"`
	}
)

func NewSettingsAPI(usecases profiledata.Usecases) *SettingsAPI {
	return newSettingsAPI(usecases, &profileAccess{})
}

func newSettingsAPI(usecases profiledata.Usecases, access *profileAccess) *SettingsAPI {
	return &SettingsAPI{usecases: usecases, access: access}
}

func (a *SettingsAPI) GetWorkspaceSettings() (*profiledata.GetWorkspaceSettingsOutput, error) {
	return respond(a.access, func(ctx context.Context) (*profiledata.GetWorkspaceSettingsOutput, apperrors.ApplicationError) {
		return a.usecases.GetWorkspaceSettings.Execute(ctx, profiledata.GetWorkspaceSettingsInput{})
	})
}

func (a *SettingsAPI) UpdateWorkspaceSettings(request UpdateWorkspaceSettingsRequest) (*profiledata.UpdateWorkspaceSettingsOutput, error) {
	return respond(a.access, func(ctx context.Context) (*profiledata.UpdateWorkspaceSettingsOutput, apperrors.ApplicationError) {
		return a.usecases.UpdateWorkspaceSettings.Execute(ctx, profiledata.UpdateWorkspaceSettingsInput{Patch: request.Patch})
	})
}

func (a *SettingsAPI) GetOnboarding() (*profiledata.GetOnboardingOutput, error) {
	return respond(a.access, func(ctx context.Context) (*profiledata.GetOnboardingOutput, apperrors.ApplicationError) {
		return a.usecases.GetOnboarding.Execute(ctx, profiledata.GetOnboardingInput{})
	})
}

func (a *SettingsAPI) UpdateOnboarding(request UpdateOnboardingRequest) (*profiledata.UpdateOnboardingOutput, error) {
	return respond(a.access, func(ctx context.Context) (*profiledata.UpdateOnboardingOutput, apperrors.ApplicationError) {
		return a.usecases.UpdateOnboarding.Execute(ctx, profiledata.UpdateOnboardingInput{Hidden: request.Hidden, Complete: request.Complete})
	})
}

func NewUIStateAPI(usecases profiledata.Usecases) *UIStateAPI {
	return newUIStateAPI(usecases, &profileAccess{})
}

func newUIStateAPI(usecases profiledata.Usecases, access *profileAccess) *UIStateAPI {
	return &UIStateAPI{usecases: usecases, access: access}
}

func (a *UIStateAPI) GetUIState() (*profiledata.GetUIStateOutput, error) {
	return respond(a.access, func(ctx context.Context) (*profiledata.GetUIStateOutput, apperrors.ApplicationError) {
		return a.usecases.GetUIState.Execute(ctx, profiledata.GetUIStateInput{})
	})
}

func (a *UIStateAPI) UpdateUIState(request UpdateUIStateRequest) error {
	_, err := respond(a.access, func(ctx context.Context) (*profiledata.UpdateUIStateOutput, apperrors.ApplicationError) {
		return a.usecases.UpdateUIState.Execute(ctx, profiledata.UpdateUIStateInput{Patch: request.Patch})
	})
	return err
}
