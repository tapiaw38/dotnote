package shortcuts

import "dotnote/internal/platform/appcontext"

type Usecases struct {
	GetStatus GetStatusUsecase
	Register  RegisterUsecase
}

func NewUsecases(contextFactory appcontext.Factory) Usecases {
	return Usecases{
		GetStatus: NewGetStatusUsecase(contextFactory),
		Register:  NewRegisterUsecase(contextFactory),
	}
}
