package terminal

import "dotnote/internal/platform/appcontext"

type Usecases struct {
	GetState   GetStateUsecase
	Configure  ConfigureUsecase
	CreateNote CreateNoteUsecase
}

func NewUsecases(factory appcontext.Factory) Usecases {
	return Usecases{GetState: NewGetStateUsecase(factory), Configure: NewConfigureUsecase(factory), CreateNote: NewCreateNoteUsecase(factory)}
}
