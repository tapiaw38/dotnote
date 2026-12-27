package libraryio

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

//go:generate mockgen -source=export_markdown_file.go -destination=mocks/export_markdown_file_mock.go -package=mocks

type (
	ExportMarkdownFileUsecase interface {
		Execute(context.Context, ExportMarkdownFileInput) (*ExportMarkdownFileOutput, apperrors.ApplicationError)
	}

	exportMarkdownFileUsecase struct {
		contextFactory appcontext.Factory
	}

	ExportMarkdownFileInput struct {
		Path   string
		NoteID string
	}

	ExportMarkdownFileOutput struct {
		Data ExportResultOutputData `json:"data"`
	}
)

func NewExportMarkdownFileUsecase(contextFactory appcontext.Factory) ExportMarkdownFileUsecase {
	return &exportMarkdownFileUsecase{contextFactory: contextFactory}
}

func (u *exportMarkdownFileUsecase) Execute(ctx context.Context, input ExportMarkdownFileInput) (*ExportMarkdownFileOutput, apperrors.ApplicationError) {
	app := u.contextFactory()
	if app.OwnsLibraryFile(input.Path) {
		return nil, apperrors.NewApplicationError(mappings.ExportLiveLibraryError, nil)
	}
	data, appErr := currentLibrary(ctx, app)
	if appErr != nil {
		return nil, appErr
	}
	note := data.NoteByID(input.NoteID)
	if note == nil || note.Trashed() {
		return nil, apperrors.NewApplicationError(mappings.NoteGetNotFoundError, nil)
	}
	result, err := app.Repositories.Exporter.ExportSingle(input.Path, *note)
	if err != nil {
		return nil, apperrors.Wrap(mappings.ExportWriteError, err)
	}
	return &ExportMarkdownFileOutput{Data: toExportResultOutputData(result)}, nil
}
