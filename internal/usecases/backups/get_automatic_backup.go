package backups

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
)

//go:generate mockgen -source=get_automatic_backup.go -destination=mocks/get_automatic_backup_mock.go -package=mocks

type (
	GetAutomaticBackupUsecase interface {
		Execute(context.Context, GetAutomaticBackupInput) (*GetAutomaticBackupOutput, apperrors.ApplicationError)
	}

	getAutomaticBackupUsecase struct {
		contextFactory appcontext.Factory
	}

	GetAutomaticBackupInput struct{}

	GetAutomaticBackupOutput struct {
		Data AutomaticStatusOutputData `json:"data"`
	}
)

func NewGetAutomaticBackupUsecase(contextFactory appcontext.Factory) GetAutomaticBackupUsecase {
	return &getAutomaticBackupUsecase{contextFactory: contextFactory}
}

func (u *getAutomaticBackupUsecase) Execute(ctx context.Context, input GetAutomaticBackupInput) (*GetAutomaticBackupOutput, apperrors.ApplicationError) {
	return &GetAutomaticBackupOutput{Data: ToAutomaticStatusOutputData(u.contextFactory().Backups.Get())}, nil
}
