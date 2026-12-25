package backups

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

//go:generate mockgen -source=restore_backup.go -destination=mocks/restore_backup_mock.go -package=mocks

type (
	RestoreBackupUsecase interface {
		Execute(context.Context, RestoreBackupInput) (*RestoreBackupOutput, apperrors.ApplicationError)
	}

	restoreBackupUsecase struct {
		contextFactory appcontext.Factory
	}

	RestoreBackupInput struct {
		Path string
	}

	RestoreBackupOutput struct {
		Data string `json:"data"`
	}
)

func NewRestoreBackupUsecase(contextFactory appcontext.Factory) RestoreBackupUsecase {
	return &restoreBackupUsecase{contextFactory: contextFactory}
}

func (u *restoreBackupUsecase) Execute(ctx context.Context, input RestoreBackupInput) (*RestoreBackupOutput, apperrors.ApplicationError) {
	app := u.contextFactory()
	recovery, err := app.Backups.Restore(ctx, input.Path, app.Config.ProfileDir)
	if err != nil {
		return nil, apperrors.Wrap(mappings.BackupRestoreError, err)
	}
	app.Backups.Restored()
	return &RestoreBackupOutput{Data: recovery}, nil
}
