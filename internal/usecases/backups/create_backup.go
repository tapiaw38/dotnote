package backups

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

//go:generate mockgen -source=create_backup.go -destination=mocks/create_backup_mock.go -package=mocks

type (
	CreateBackupUsecase interface {
		Execute(context.Context, CreateBackupInput) (*CreateBackupOutput, apperrors.ApplicationError)
	}

	createBackupUsecase struct {
		contextFactory appcontext.Factory
	}

	CreateBackupInput struct {
		Path    string
		Replace bool
	}

	CreateBackupOutput struct{}
)

func NewCreateBackupUsecase(contextFactory appcontext.Factory) CreateBackupUsecase {
	return &createBackupUsecase{contextFactory: contextFactory}
}

func (u *createBackupUsecase) Execute(ctx context.Context, input CreateBackupInput) (*CreateBackupOutput, apperrors.ApplicationError) {
	if err := u.contextFactory().Backups.Create(ctx, input.Path, input.Replace); err != nil {
		return nil, apperrors.Wrap(mappings.BackupCreateError, err)
	}
	return &CreateBackupOutput{}, nil
}
