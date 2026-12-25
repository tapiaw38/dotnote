package backups

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

//go:generate mockgen -source=apply_automatic_backup.go -destination=mocks/apply_automatic_backup_mock.go -package=mocks

type (
	ApplyAutomaticBackupUsecase interface {
		Execute(context.Context, ApplyAutomaticBackupInput) (*ApplyAutomaticBackupOutput, apperrors.ApplicationError)
	}

	applyAutomaticBackupUsecase struct {
		contextFactory appcontext.Factory
	}

	ApplyAutomaticBackupInput struct {
		Folder string
	}

	ApplyAutomaticBackupOutput struct {
		Data AutomaticStatusOutputData `json:"data"`
	}
)

func NewApplyAutomaticBackupUsecase(contextFactory appcontext.Factory) ApplyAutomaticBackupUsecase {
	return &applyAutomaticBackupUsecase{contextFactory: contextFactory}
}

func (u *applyAutomaticBackupUsecase) Execute(ctx context.Context, input ApplyAutomaticBackupInput) (*ApplyAutomaticBackupOutput, apperrors.ApplicationError) {
	status, err := u.contextFactory().Backups.Apply(input.Folder)
	if err != nil {
		return nil, apperrors.Wrap(mappings.BackupAutomaticError, err)
	}
	return &ApplyAutomaticBackupOutput{Data: ToAutomaticStatusOutputData(status)}, nil
}
