package backups

import (
	"context"

	"dotnote/internal/usecases/library"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

//go:generate mockgen -source=read_backup.go -destination=mocks/read_backup_mock.go -package=mocks

type (
	ReadBackupUsecase interface {
		Execute(context.Context, ReadBackupInput) (*ReadBackupOutput, apperrors.ApplicationError)
	}

	readBackupUsecase struct {
		contextFactory appcontext.Factory
	}

	ReadBackupInput struct {
		Path string
	}

	ReadBackupOutput struct {
		Data library.LibraryOutputData `json:"data"`
	}
)

func NewReadBackupUsecase(contextFactory appcontext.Factory) ReadBackupUsecase {
	return &readBackupUsecase{contextFactory: contextFactory}
}

func (u *readBackupUsecase) Execute(ctx context.Context, input ReadBackupInput) (*ReadBackupOutput, apperrors.ApplicationError) {
	lib, err := u.contextFactory().Backups.Read(ctx, input.Path)
	if err != nil {
		return nil, apperrors.Wrap(mappings.BackupReadError, err)
	}
	return &ReadBackupOutput{Data: library.ToLibraryOutputData(*lib)}, nil
}
