package htmlexport

import (
	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

func render(app *appcontext.Context, page Page, pages []Page) (string, apperrors.ApplicationError) {
	rendered, err := renderer{app.Repositories.Attachments}.renderPage(page, pages)
	if err != nil {
		return "", apperrors.NewApplicationError(mappings.ExportRenderError, err)
	}
	return rendered, nil
}

func write(app *appcontext.Context, path, content string) apperrors.ApplicationError {
	if err := app.Repositories.Documents.Write(path, []byte(content)); err != nil {
		return apperrors.NewApplicationError(mappings.ExportHTMLWriteError, err)
	}
	return nil
}
