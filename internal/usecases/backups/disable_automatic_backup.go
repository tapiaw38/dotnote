package backups

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

//go:generate mockgen -source=disable_automatic_backup.go -destination=mocks/disable_automatic_backup_mock.go -package=mocks

type (
	DisableAutomaticBackupUsecase interface {
		Execute(context.Context, DisableAutomaticBackupInput) (*DisableAutomaticBackupOutput, apperrors.ApplicationError)
	}

	disableAutomaticBackupUsecase struct {
		contextFactory appcontext.Factory
	}

	DisableAutomaticBackupInput struct{}

	DisableAutomaticBackupOutput struct {
		Data AutomaticStatusOutputData `json:"data"`
	}
)

func NewDisableAutomaticBackupUsecase(contextFactory appcontext.Factory) DisableAutomaticBackupUsecase {
	return &disableAutomaticBackupUsecase{contextFactory: contextFactory}
}

func (u *disableAutomaticBackupUsecase) Execute(ctx context.Context, input DisableAutomaticBackupInput) (*DisableAutomaticBackupOutput, apperrors.ApplicationError) {
	status, err := u.contextFactory().Backups.Disable()
	if err != nil {
		return nil, apperrors.Wrap(mappings.BackupAutomaticError, err)
	}
	return &DisableAutomaticBackupOutput{Data: ToAutomaticStatusOutputData(status)}, nil
}
