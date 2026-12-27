package htmlexport

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

//go:generate mockgen -source=export_note_html.go -destination=mocks/export_note_html_mock.go -package=mocks

type (
	ExportNoteHTMLUsecase interface {
		Execute(context.Context, ExportNoteHTMLInput) (*ExportNoteHTMLOutput, apperrors.ApplicationError)
	}

	exportNoteHTMLUsecase struct {
		contextFactory appcontext.Factory
	}

	ExportNoteHTMLInput struct {
		Path  string
		Page  Page
		Pages []Page
	}

	ExportNoteHTMLOutput struct{}
)

func NewExportNoteHTMLUsecase(contextFactory appcontext.Factory) ExportNoteHTMLUsecase {
	return &exportNoteHTMLUsecase{contextFactory: contextFactory}
}

func (u *exportNoteHTMLUsecase) Execute(ctx context.Context, input ExportNoteHTMLInput) (*ExportNoteHTMLOutput, apperrors.ApplicationError) {
	app := u.contextFactory()
	if app.OwnsLibraryFile(input.Path) {
		return nil, apperrors.NewApplicationError(mappings.ExportLiveLibraryError, nil)
	}
	rendered, err := render(app, input.Page, input.Pages)
	if err != nil {
		return nil, err
	}
	if err := write(app, input.Path, rendered); err != nil {
		return nil, err
	}
	return &ExportNoteHTMLOutput{}, nil
}
