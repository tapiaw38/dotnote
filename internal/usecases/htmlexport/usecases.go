package htmlexport

import "dotnote/internal/platform/appcontext"

type Usecases struct {
	RenderPageHTML     RenderPageHTMLUsecase
	ExportNoteHTML     ExportNoteHTMLUsecase
	ExportNotebookHTML ExportNotebookHTMLUsecase
	ExportNotePDF      ExportNotePDFUsecase
}

func NewUsecases(contextFactory appcontext.Factory) Usecases {
	return Usecases{
		RenderPageHTML:     NewRenderPageHTMLUsecase(contextFactory),
		ExportNoteHTML:     NewExportNoteHTMLUsecase(contextFactory),
		ExportNotebookHTML: NewExportNotebookHTMLUsecase(contextFactory),
		ExportNotePDF:      NewExportNotePDFUsecase(contextFactory),
	}
}
