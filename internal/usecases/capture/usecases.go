package capture

import "dotnote/internal/platform/appcontext"

type Usecases struct {
	SaveQuickNote     SaveQuickNoteUsecase
	GetCaptureContext GetCaptureContextUsecase
	SubmitQuickNote   SubmitQuickNoteUsecase
}

func NewUsecases(contextFactory appcontext.Factory) Usecases {
	return Usecases{
		SaveQuickNote:     NewSaveQuickNoteUsecase(contextFactory),
		GetCaptureContext: NewGetCaptureContextUsecase(contextFactory),
		SubmitQuickNote:   NewSubmitQuickNoteUsecase(contextFactory),
	}
}
