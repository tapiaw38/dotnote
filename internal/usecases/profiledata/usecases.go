package profiledata

import "dotnote/internal/platform/appcontext"

type Usecases struct {
	GetWorkspaceSettings    GetWorkspaceSettingsUsecase
	UpdateWorkspaceSettings UpdateWorkspaceSettingsUsecase
	GetUIState              GetUIStateUsecase
	UpdateUIState           UpdateUIStateUsecase
	GetOnboarding           GetOnboardingUsecase
	UpdateOnboarding        UpdateOnboardingUsecase
}

func NewUsecases(contextFactory appcontext.Factory) Usecases {
	return Usecases{
		GetWorkspaceSettings:    NewGetWorkspaceSettingsUsecase(contextFactory),
		UpdateWorkspaceSettings: NewUpdateWorkspaceSettingsUsecase(contextFactory),
		GetUIState:              NewGetUIStateUsecase(contextFactory),
		UpdateUIState:           NewUpdateUIStateUsecase(contextFactory),
		GetOnboarding:           NewGetOnboardingUsecase(contextFactory),
		UpdateOnboarding:        NewUpdateOnboardingUsecase(contextFactory),
	}
}
