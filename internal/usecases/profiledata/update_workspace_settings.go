package profiledata

import (
	"context"

	"dotnote/internal/adapters/datasources/profilefiles"
	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
)

//go:generate mockgen -source=update_workspace_settings.go -destination=mocks/update_workspace_settings_mock.go -package=mocks

type (
	UpdateWorkspaceSettingsUsecase interface {
		Execute(context.Context, UpdateWorkspaceSettingsInput) (*UpdateWorkspaceSettingsOutput, apperrors.ApplicationError)
	}

	updateWorkspaceSettingsUsecase struct {
		contextFactory appcontext.Factory
	}

	UpdateWorkspaceSettingsInput struct {
		Patch map[string]any
	}

	UpdateWorkspaceSettingsOutput struct {
		Data WorkspaceSettingsOutputData `json:"data"`
	}
)

func NewUpdateWorkspaceSettingsUsecase(contextFactory appcontext.Factory) UpdateWorkspaceSettingsUsecase {
	return &updateWorkspaceSettingsUsecase{contextFactory: contextFactory}
}

func (u *updateWorkspaceSettingsUsecase) Execute(ctx context.Context, input UpdateWorkspaceSettingsInput) (*UpdateWorkspaceSettingsOutput, apperrors.ApplicationError) {
	app := u.contextFactory()
	current, appErr := readDocument(app, profilefiles.WorkspaceSettingsDocument)
	if appErr != nil {
		return nil, appErr
	}
	settings, values, appErr := mergeSettings(current, input.Patch)
	if appErr != nil {
		return nil, appErr
	}
	if appErr := writeDocument(app, profilefiles.WorkspaceSettingsDocument, current, values); appErr != nil {
		return nil, appErr
	}
	return &UpdateWorkspaceSettingsOutput{Data: toWorkspaceSettingsOutputData(settings)}, nil
}
