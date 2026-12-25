package backups

import "dotnote/internal/platform/appcontext"

type Usecases struct {
	CreateBackup           CreateBackupUsecase
	ReadBackup             ReadBackupUsecase
	RestoreBackup          RestoreBackupUsecase
	GetAutomaticBackup     GetAutomaticBackupUsecase
	ApplyAutomaticBackup   ApplyAutomaticBackupUsecase
	DisableAutomaticBackup DisableAutomaticBackupUsecase
	RunAutomaticBackup     RunAutomaticBackupUsecase
}

func NewUsecases(contextFactory appcontext.Factory) Usecases {
	return Usecases{
		CreateBackup:           NewCreateBackupUsecase(contextFactory),
		ReadBackup:             NewReadBackupUsecase(contextFactory),
		RestoreBackup:          NewRestoreBackupUsecase(contextFactory),
		GetAutomaticBackup:     NewGetAutomaticBackupUsecase(contextFactory),
		ApplyAutomaticBackup:   NewApplyAutomaticBackupUsecase(contextFactory),
		DisableAutomaticBackup: NewDisableAutomaticBackupUsecase(contextFactory),
		RunAutomaticBackup:     NewRunAutomaticBackupUsecase(contextFactory),
	}
}
