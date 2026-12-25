package libraryio

import "dotnote/internal/platform/appcontext"

type Usecases struct {
	ImportMarkdownFile   ImportMarkdownFileUsecase
	ImportMarkdownFolder ImportMarkdownFolderUsecase
	ExportMarkdownTree   ExportMarkdownTreeUsecase
	ExportMarkdownFile   ExportMarkdownFileUsecase
}

func NewUsecases(contextFactory appcontext.Factory) Usecases {
	return Usecases{
		ImportMarkdownFile:   NewImportMarkdownFileUsecase(contextFactory),
		ImportMarkdownFolder: NewImportMarkdownFolderUsecase(contextFactory),
		ExportMarkdownTree:   NewExportMarkdownTreeUsecase(contextFactory),
		ExportMarkdownFile:   NewExportMarkdownFileUsecase(contextFactory),
	}
}
