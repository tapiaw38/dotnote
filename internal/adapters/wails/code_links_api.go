package wailsadapter

import (
	"context"

	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/usecases/codelinks"
)

type (
	CodeLinksAPI struct {
		usecase codelinks.FolderUsecase
		access  *profileAccess
	}
	CodeFolderRequest struct {
		NotebookID string `json:"notebookId"`
		Folder     string `json:"folder"`
	}
)

func newCodeLinksAPI(usecase codelinks.FolderUsecase, access *profileAccess) *CodeLinksAPI {
	return &CodeLinksAPI{usecase: usecase, access: access}
}

func (a *CodeLinksAPI) GetFolder(request CodeFolderRequest) (*codelinks.FolderOutput, error) {
	return respond(a.access, func(ctx context.Context) (*codelinks.FolderOutput, apperrors.ApplicationError) {
		return a.usecase.Get(ctx, codelinks.FolderInput{NotebookID: request.NotebookID})
	})
}

func (a *CodeLinksAPI) SetFolder(request CodeFolderRequest) (*codelinks.FolderOutput, error) {
	return respond(a.access, func(ctx context.Context) (*codelinks.FolderOutput, apperrors.ApplicationError) {
		return a.usecase.Set(ctx, codelinks.FolderInput{NotebookID: request.NotebookID, Folder: request.Folder})
	})
}
