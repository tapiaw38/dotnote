package profiledata

import (
	"context"
	"encoding/json"

	"dotnote/internal/adapters/datasources/profilefiles"
	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

//go:generate mockgen -source=get_workspace_settings.go -destination=mocks/get_workspace_settings_mock.go -package=mocks

type (
	GetWorkspaceSettingsUsecase interface {
		Execute(context.Context, GetWorkspaceSettingsInput) (*GetWorkspaceSettingsOutput, apperrors.ApplicationError)
	}

	getWorkspaceSettingsUsecase struct {
		contextFactory appcontext.Factory
	}

	GetWorkspaceSettingsInput struct{}

	GetWorkspaceSettingsOutput struct {
		Data WorkspaceSettingsOutputData `json:"data"`
	}
)

func NewGetWorkspaceSettingsUsecase(contextFactory appcontext.Factory) GetWorkspaceSettingsUsecase {
	return &getWorkspaceSettingsUsecase{contextFactory: contextFactory}
}

func (u *getWorkspaceSettingsUsecase) Execute(ctx context.Context, input GetWorkspaceSettingsInput) (*GetWorkspaceSettingsOutput, apperrors.ApplicationError) {
	raw, err := u.contextFactory().Repositories.Profile.Read(profilefiles.WorkspaceSettingsDocument)
	if err != nil {
		return nil, apperrors.NewApplicationError(mappings.ProfileDocumentReadError, err)
	}
	document, appErr := parseDocument(raw)
	if appErr != nil {
		return nil, appErr
	}
	encoded, err := json.Marshal(document)
	if err != nil {
		return nil, apperrors.NewApplicationError(mappings.ProfileDocumentReadError, err)
	}
	return &GetWorkspaceSettingsOutput{Data: toWorkspaceSettingsOutputData(profilefiles.DecodeWorkspaceSettings(encoded))}, nil
}
