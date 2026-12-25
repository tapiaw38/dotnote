package libraryio

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

//go:generate mockgen -source=export_markdown_tree.go -destination=mocks/export_markdown_tree_mock.go -package=mocks

type (
	ExportMarkdownTreeUsecase interface {
		Execute(context.Context, ExportMarkdownTreeInput) (*ExportMarkdownTreeOutput, apperrors.ApplicationError)
	}

	exportMarkdownTreeUsecase struct {
		contextFactory appcontext.Factory
	}

	ExportMarkdownTreeInput struct {
		Parent     string
		NotebookID *string
	}

	ExportMarkdownTreeOutput struct {
		Data ExportResultOutputData `json:"data"`
	}
)

func NewExportMarkdownTreeUsecase(contextFactory appcontext.Factory) ExportMarkdownTreeUsecase {
	return &exportMarkdownTreeUsecase{contextFactory: contextFactory}
}

func (u *exportMarkdownTreeUsecase) Execute(ctx context.Context, input ExportMarkdownTreeInput) (*ExportMarkdownTreeOutput, apperrors.ApplicationError) {
	app := u.contextFactory()
	data, appErr := currentLibrary(ctx, app)
	if appErr != nil {
		return nil, appErr
	}
	result, err := app.Repositories.Exporter.ExportTree(input.Parent, data, input.NotebookID)
	if err != nil {
		return nil, apperrors.Wrap(mappings.ExportWriteError, err)
	}
	return &ExportMarkdownTreeOutput{Data: toExportResultOutputData(result)}, nil
}
