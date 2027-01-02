package cloudsync

type Usecases struct {
	GetStatus    GetSyncStatusUsecase
	StartSetup   StartSyncSetupUsecase
	ConfirmSetup ConfirmSyncSetupUsecase
	Join         JoinSyncUsecase
	Resume       ResumeSyncUsecase
	CancelSetup  CancelSyncSetupUsecase
	SyncNow      SyncNowUsecase
	ShowCode     ShowSyncRecoveryCodeUsecase
	Disable      DisableSyncUsecase
	DeleteRemote DeleteCloudCopyUsecase
	SetImages    SetSyncImageCompressionUsecase
	ListUnused   ListUnusedImagesUsecase
	DeleteUnused DeleteUnusedImagesUsecase
}

func NewUsecases(service *Service) Usecases {
	return Usecases{
		GetStatus:    NewGetSyncStatusUsecase(service),
		StartSetup:   NewStartSyncSetupUsecase(service),
		ConfirmSetup: NewConfirmSyncSetupUsecase(service),
		Join:         NewJoinSyncUsecase(service),
		Resume:       NewResumeSyncUsecase(service),
		CancelSetup:  NewCancelSyncSetupUsecase(service),
		SyncNow:      NewSyncNowUsecase(service),
		ShowCode:     NewShowSyncRecoveryCodeUsecase(service),
		Disable:      NewDisableSyncUsecase(service),
		DeleteRemote: NewDeleteCloudCopyUsecase(service),
		SetImages:    NewSetSyncImageCompressionUsecase(service),
		ListUnused:   NewListUnusedImagesUsecase(service),
		DeleteUnused: NewDeleteUnusedImagesUsecase(service),
	}
}
