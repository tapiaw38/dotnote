package libraryio

import (
	"context"

	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

//go:generate mockgen -source=import_markdown_folder.go -destination=mocks/import_markdown_folder_mock.go -package=mocks

type (
	ImportMarkdownFolderUsecase interface {
		Execute(context.Context, ImportMarkdownFolderInput) (*ImportMarkdownFolderOutput, apperrors.ApplicationError)
	}

	importMarkdownFolderUsecase struct {
		contextFactory appcontext.Factory
	}

	ImportMarkdownFolderInput struct {
		Path           string
		NotebookID     *string
		CreateNotebook bool
	}

	ImportMarkdownFolderOutput struct {
		Data int `json:"data"`
	}
)

func NewImportMarkdownFolderUsecase(contextFactory appcontext.Factory) ImportMarkdownFolderUsecase {
	return &importMarkdownFolderUsecase{contextFactory: contextFactory}
}

func (u *importMarkdownFolderUsecase) Execute(ctx context.Context, input ImportMarkdownFolderInput) (*ImportMarkdownFolderOutput, apperrors.ApplicationError) {
	app := u.contextFactory()
	scanned, err := app.Repositories.Scanner.ScanFolder(input.Path)
	if err != nil {
		return nil, apperrors.Wrap(mappings.ImportReadError, err)
	}
	if len(scanned.Files) == 0 {
		return &ImportMarkdownFolderOutput{}, nil
	}
	count := 0
	appErr := changeLibrary(ctx, app, func(data *domain.Library) apperrors.ApplicationError {
		var importErr apperrors.ApplicationError
		count, importErr = importFolder(data, scanned, input.NotebookID, input.CreateNotebook)
		return importErr
	})
	if appErr != nil {
		return nil, appErr
	}
	return &ImportMarkdownFolderOutput{Data: count}, nil
}
