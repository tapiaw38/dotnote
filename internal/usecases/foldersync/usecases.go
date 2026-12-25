package foldersync

import "dotnote/internal/platform/appcontext"

type Usecases struct {
	Status       StatusUsecase
	Enable       EnableUsecase
	Disable      DisableUsecase
	RecreateFile RecreateFileUsecase
	SkipNote     SkipNoteUsecase
	CheckRelink  CheckRelinkUsecase
	Relink       RelinkUsecase
	Suggest      SuggestUsecase
	SyncNow      SyncNowUsecase
}

func NewUsecases(contextFactory appcontext.Factory) Usecases {
	return Usecases{
		Status:       NewStatusUsecase(contextFactory),
		Enable:       NewEnableUsecase(contextFactory),
		Disable:      NewDisableUsecase(contextFactory),
		RecreateFile: NewRecreateFileUsecase(contextFactory),
		SkipNote:     NewSkipNoteUsecase(contextFactory),
		CheckRelink:  NewCheckRelinkUsecase(contextFactory),
		Relink:       NewRelinkUsecase(contextFactory),
		Suggest:      NewSuggestUsecase(contextFactory),
		SyncNow:      NewSyncNowUsecase(contextFactory),
	}
}
