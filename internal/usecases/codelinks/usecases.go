package codelinks

import "dotnote/internal/platform/appcontext"

type Usecases struct {
	Folder FolderUsecase
	Editor EditorUsecase
}

func NewUsecases(contextFactory appcontext.Factory) Usecases {
	return Usecases{Folder: NewFolderUsecase(contextFactory), Editor: NewEditorUsecase(contextFactory)}
}
