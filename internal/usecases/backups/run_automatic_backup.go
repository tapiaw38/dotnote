package backups

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
)

//go:generate mockgen -source=run_automatic_backup.go -destination=mocks/run_automatic_backup_mock.go -package=mocks

type (
	RunAutomaticBackupUsecase interface {
		Execute(context.Context, RunAutomaticBackupInput) (*RunAutomaticBackupOutput, apperrors.ApplicationError)
	}

	runAutomaticBackupUsecase struct {
		contextFactory appcontext.Factory
	}

	RunAutomaticBackupInput struct{}

	RunAutomaticBackupOutput struct {
		Data AutomaticStatusOutputData `json:"data"`
	}
)

func NewRunAutomaticBackupUsecase(contextFactory appcontext.Factory) RunAutomaticBackupUsecase {
	return &runAutomaticBackupUsecase{contextFactory: contextFactory}
}

func (u *runAutomaticBackupUsecase) Execute(ctx context.Context, input RunAutomaticBackupInput) (*RunAutomaticBackupOutput, apperrors.ApplicationError) {
	return &RunAutomaticBackupOutput{Data: ToAutomaticStatusOutputData(u.contextFactory().Backups.Now())}, nil
}
