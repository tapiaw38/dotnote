package libraryio

import (
	"context"

	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"

	"github.com/google/uuid"
)

//go:generate mockgen -source=import_markdown_file.go -destination=mocks/import_markdown_file_mock.go -package=mocks

type (
	ImportMarkdownFileUsecase interface {
		Execute(context.Context, ImportMarkdownFileInput) (*ImportMarkdownFileOutput, apperrors.ApplicationError)
	}

	importMarkdownFileUsecase struct {
		contextFactory appcontext.Factory
	}

	ImportMarkdownFileInput struct {
		Path       string
		NotebookID *string
	}

	ImportMarkdownFileOutput struct {
		Data string `json:"data"`
	}
)

func NewImportMarkdownFileUsecase(contextFactory appcontext.Factory) ImportMarkdownFileUsecase {
	return &importMarkdownFileUsecase{contextFactory: contextFactory}
}

func (u *importMarkdownFileUsecase) Execute(ctx context.Context, input ImportMarkdownFileInput) (*ImportMarkdownFileOutput, apperrors.ApplicationError) {
	app := u.contextFactory()
	scanned, err := app.Repositories.Scanner.ScanFile(input.Path)
	if err != nil {
		return nil, apperrors.Wrap(mappings.ImportReadError, err)
	}
	id := uuid.NewString()
	appErr := changeLibrary(ctx, app, func(data *domain.Library) apperrors.ApplicationError {
		if err := requireDestination(data, input.NotebookID); err != nil {
			return err
		}
		if len(scanned.Files) == 0 {
			return apperrors.NewApplicationError(mappings.ImportEmptyError, nil)
		}
		data.Notes = append(data.Notes, importedNote(id, input.NotebookID, scanned.Files[0]))
		return nil
	})
	if appErr != nil {
		return nil, appErr
	}
	return &ImportMarkdownFileOutput{Data: id}, nil
}
