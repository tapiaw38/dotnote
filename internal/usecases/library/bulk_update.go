package library

import (
	"context"

	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

//go:generate mockgen -source=bulk_update.go -destination=mocks/bulk_update_mock.go -package=mocks

type (
	BulkUpdateUsecase interface {
		Execute(context.Context, BulkUpdateInput) (*BulkUpdateOutput, apperrors.ApplicationError)
	}

	bulkUpdateUsecase struct {
		contextFactory appcontext.Factory
	}

	BulkUpdateInput struct {
		NoteIDs   []string
		Operation BulkOperation
	}

	BulkUpdateOutput struct {
		Data BulkUndoOutputData `json:"data"`
	}
)

func NewBulkUpdateUsecase(contextFactory appcontext.Factory) BulkUpdateUsecase {
	return &bulkUpdateUsecase{contextFactory: contextFactory}
}

func (u *bulkUpdateUsecase) Execute(ctx context.Context, input BulkUpdateInput) (*BulkUpdateOutput, apperrors.ApplicationError) {
	app := u.contextFactory()
	now := app.Config.Now()
	operation, err := input.Operation.normalized(input.NoteIDs)
	if err != nil {
		return nil, err
	}
	var previous []domain.Note
	err = updateLibrary(ctx, app, mappings.LibrarySaveError, func(lib *domain.Library) apperrors.ApplicationError {
		var applyErr apperrors.ApplicationError
		previous, applyErr = operation.apply(lib, input.NoteIDs, now)
		return applyErr
	})
	if err != nil {
		return nil, err
	}
	return &BulkUpdateOutput{Data: BulkUndoOutputData{Notes: toNoteOutputDataList(previous)}}, nil
}
