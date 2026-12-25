package localapi

import "dotnote/internal/platform/appcontext"

type Usecases struct {
	GetState        GetStateUsecase
	Configure       ConfigureUsecase
	RegenerateToken RegenerateTokenUsecase
	StartSaved      StartSavedUsecase
}

func NewUsecases(contextFactory appcontext.Factory) Usecases {
	return Usecases{
		GetState:        NewGetStateUsecase(contextFactory),
		Configure:       NewConfigureUsecase(contextFactory),
		RegenerateToken: NewRegenerateTokenUsecase(contextFactory),
		StartSaved:      NewStartSavedUsecase(contextFactory),
	}
}
