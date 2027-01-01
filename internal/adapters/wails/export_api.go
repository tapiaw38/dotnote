//go:build !android && !ios

package wailsadapter

import (
	"context"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/usecases/htmlexport"
)

type (
	PageRequest struct {
		ID       string `json:"id"`
		Title    string `json:"title"`
		Filename string `json:"filename"`
		HTML     string `json:"html"`
	}
	ExportAPI struct {
		usecases htmlexport.Usecases
		access   *profileAccess
	}

	RenderPageHTMLRequest struct {
		Page  PageRequest   `json:"page"`
		Pages []PageRequest `json:"pages"`
	}

	ExportNoteHTMLRequest struct {
		Path  string        `json:"path"`
		Page  PageRequest   `json:"page"`
		Pages []PageRequest `json:"pages"`
	}

	ExportNotebookHTMLRequest struct {
		Folder string        `json:"folder"`
		Pages  []PageRequest `json:"pages"`
	}

	ExportNotePDFRequest struct {
		Path     string        `json:"path"`
		Page     PageRequest   `json:"page"`
		Pages    []PageRequest `json:"pages"`
		PageSize string        `json:"pageSize"`
	}
)

func NewExportAPI(usecases htmlexport.Usecases) *ExportAPI {
	return newExportAPI(usecases, &profileAccess{})
}

func newExportAPI(usecases htmlexport.Usecases, access *profileAccess) *ExportAPI {
	return &ExportAPI{usecases: usecases, access: access}
}

func (a *ExportAPI) RenderPageHTML(request RenderPageHTMLRequest) (*htmlexport.RenderPageHTMLOutput, error) {
	return respond(a.access, func(ctx context.Context) (*htmlexport.RenderPageHTMLOutput, apperrors.ApplicationError) {
		return a.usecases.RenderPageHTML.Execute(ctx, htmlexport.RenderPageHTMLInput{Page: htmlexport.Page(request.Page), Pages: toPages(request.Pages)})
	})
}

func (a *ExportAPI) ExportNoteHTML(request ExportNoteHTMLRequest) error {
	_, err := respond(a.access, func(ctx context.Context) (*htmlexport.ExportNoteHTMLOutput, apperrors.ApplicationError) {
		return a.usecases.ExportNoteHTML.Execute(ctx, htmlexport.ExportNoteHTMLInput{Path: request.Path, Page: htmlexport.Page(request.Page), Pages: toPages(request.Pages)})
	})
	return err
}

func (a *ExportAPI) ExportNotebookHTML(request ExportNotebookHTMLRequest) (*htmlexport.ExportNotebookHTMLOutput, error) {
	return respond(a.access, func(ctx context.Context) (*htmlexport.ExportNotebookHTMLOutput, apperrors.ApplicationError) {
		return a.usecases.ExportNotebookHTML.Execute(ctx, htmlexport.ExportNotebookHTMLInput{Folder: request.Folder, Pages: toPages(request.Pages)})
	})
}

func (a *ExportAPI) ExportNotePDF(request ExportNotePDFRequest) error {
	_, err := respond(a.access, func(ctx context.Context) (*htmlexport.ExportNotePDFOutput, apperrors.ApplicationError) {
		return a.usecases.ExportNotePDF.Execute(ctx, htmlexport.ExportNotePDFInput{Path: request.Path, Page: htmlexport.Page(request.Page), Pages: toPages(request.Pages), PageSize: request.PageSize})
	})
	return err
}

func toPages(requests []PageRequest) []htmlexport.Page {
	pages := make([]htmlexport.Page, 0, len(requests))
	for _, request := range requests {
		pages = append(pages, htmlexport.Page(request))
	}
	return pages
}
