package htmlexport

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

//go:generate mockgen -source=export_note_pdf.go -destination=mocks/export_note_pdf_mock.go -package=mocks

type (
	ExportNotePDFUsecase interface {
		Execute(context.Context, ExportNotePDFInput) (*ExportNotePDFOutput, apperrors.ApplicationError)
	}

	exportNotePDFUsecase struct {
		contextFactory appcontext.Factory
	}

	ExportNotePDFInput struct {
		Path     string
		Page     Page
		Pages    []Page
		PageSize string
	}

	ExportNotePDFOutput struct{}
)

func NewExportNotePDFUsecase(contextFactory appcontext.Factory) ExportNotePDFUsecase {
	return &exportNotePDFUsecase{contextFactory: contextFactory}
}

func (u *exportNotePDFUsecase) Execute(ctx context.Context, input ExportNotePDFInput) (*ExportNotePDFOutput, apperrors.ApplicationError) {
	app := u.contextFactory()
	if app.OwnsLibraryFile(input.Path) {
		return nil, apperrors.NewApplicationError(mappings.ExportLiveLibraryError, nil)
	}
	rendered, err := render(app, input.Page, input.Pages)
	if err != nil {
		return nil, err
	}
	if err := app.Integrations.PDF.Print(rendered, input.Path, input.PageSize); err != nil {
		return nil, apperrors.Wrap(mappings.ExportPDFError, err)
	}
	return &ExportNotePDFOutput{}, nil
}
