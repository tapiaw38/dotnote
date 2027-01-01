//go:build !android && !ios

package wailsadapter

import (
	"context"

	"dotnote/internal/domain"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/usecases/codelinks"
)

type (
	CodeEditorRequest struct {
		Editor   string `json:"editor"`
		Terminal string `json:"terminal"`
		Command  string `json:"command"`
	}
	OpenCodeRequest struct {
		NotebookID string `json:"notebookId"`
		Path       string `json:"path"`
		Line       int    `json:"line"`
	}
	CodeLinksAPI struct {
		folders codelinks.FolderUsecase
		editor  codelinks.EditorUsecase
		access  *profileAccess
	}
	CodeFolderRequest struct {
		NotebookID string `json:"notebookId"`
		Folder     string `json:"folder"`
	}
)

func newCodeLinksAPI(folders codelinks.FolderUsecase, editor codelinks.EditorUsecase, access *profileAccess) *CodeLinksAPI {
	return &CodeLinksAPI{folders: folders, editor: editor, access: access}
}

func (a *CodeLinksAPI) GetFolder(request CodeFolderRequest) (*codelinks.FolderOutput, error) {
	return respond(a.access, func(ctx context.Context) (*codelinks.FolderOutput, apperrors.ApplicationError) {
		return a.folders.Get(ctx, codelinks.FolderInput{NotebookID: request.NotebookID})
	})
}

func (a *CodeLinksAPI) SetFolder(request CodeFolderRequest) (*codelinks.FolderOutput, error) {
	return respond(a.access, func(ctx context.Context) (*codelinks.FolderOutput, apperrors.ApplicationError) {
		return a.folders.Set(ctx, codelinks.FolderInput{NotebookID: request.NotebookID, Folder: request.Folder})
	})
}

func (a *CodeLinksAPI) GetEditor() (*codelinks.EditorOutput, error) {
	return respond(a.access, func(ctx context.Context) (*codelinks.EditorOutput, apperrors.ApplicationError) {
		return a.editor.Get(ctx, codelinks.EditorInput{})
	})
}

func (a *CodeLinksAPI) SetEditor(request CodeEditorRequest) (*codelinks.EditorOutput, error) {
	return respond(a.access, func(ctx context.Context) (*codelinks.EditorOutput, apperrors.ApplicationError) {
		settings := domain.CodeEditorSettings{Editor: request.Editor, Terminal: request.Terminal, Command: request.Command}
		return a.editor.Set(ctx, codelinks.EditorInput{Settings: settings})
	})
}

func (a *CodeLinksAPI) OpenCode(request OpenCodeRequest) error {
	_, err := respond(a.access, func(ctx context.Context) (*codelinks.EditorOutput, apperrors.ApplicationError) {
		return a.editor.Open(ctx, codelinks.EditorInput{NotebookID: request.NotebookID, Path: request.Path, Line: request.Line})
	})
	return err
}
