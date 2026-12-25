package library

import (
	"context"

	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

//go:generate mockgen -source=bulk_restore.go -destination=mocks/bulk_restore_mock.go -package=mocks

type (
	BulkRestoreUsecase interface {
		Execute(context.Context, BulkRestoreInput) (*BulkRestoreOutput, apperrors.ApplicationError)
	}

	bulkRestoreUsecase struct {
		contextFactory appcontext.Factory
	}

	BulkRestoreInput struct {
		Notes []NoteFields
	}

	BulkRestoreOutput struct{}
)

func NewBulkRestoreUsecase(contextFactory appcontext.Factory) BulkRestoreUsecase {
	return &bulkRestoreUsecase{contextFactory: contextFactory}
}

func (u *bulkRestoreUsecase) Execute(ctx context.Context, input BulkRestoreInput) (*BulkRestoreOutput, apperrors.ApplicationError) {
	if len(input.Notes) == 0 {
		return nil, apperrors.NewApplicationError(mappings.NoteRestoreInvalidError, nil)
	}
	err := updateLibrary(ctx, u.contextFactory(), mappings.LibrarySaveError, func(lib *domain.Library) apperrors.ApplicationError {
		restoreNotes(lib, input.Notes)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &BulkRestoreOutput{}, nil
}
