//go:build !android && !ios

package wailsadapter

import (
	"context"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/usecases/libraryio"
)

type (
	LibraryIOAPI struct {
		usecases libraryio.Usecases
		access   *profileAccess
	}

	ImportMarkdownFileRequest struct {
		Path       string  `json:"path"`
		NotebookID *string `json:"notebookId"`
	}

	ImportMarkdownFolderRequest struct {
		Path           string  `json:"path"`
		NotebookID     *string `json:"notebookId"`
		CreateNotebook bool    `json:"createNotebook"`
	}

	ExportMarkdownTreeRequest struct {
		Parent     string  `json:"parent"`
		NotebookID *string `json:"notebookId"`
	}

	ExportMarkdownFileRequest struct {
		Path   string `json:"path"`
		NoteID string `json:"noteId"`
	}
)

func NewLibraryIOAPI(usecases libraryio.Usecases) *LibraryIOAPI {
	return newLibraryIOAPI(usecases, &profileAccess{})
}

func newLibraryIOAPI(usecases libraryio.Usecases, access *profileAccess) *LibraryIOAPI {
	return &LibraryIOAPI{usecases: usecases, access: access}
}

func (a *LibraryIOAPI) ImportMarkdownFile(request ImportMarkdownFileRequest) (*libraryio.ImportMarkdownFileOutput, error) {
	return respond(a.access, func(ctx context.Context) (*libraryio.ImportMarkdownFileOutput, apperrors.ApplicationError) {
		return a.usecases.ImportMarkdownFile.Execute(ctx, libraryio.ImportMarkdownFileInput{Path: request.Path, NotebookID: request.NotebookID})
	})
}

func (a *LibraryIOAPI) ImportMarkdownFolder(request ImportMarkdownFolderRequest) (*libraryio.ImportMarkdownFolderOutput, error) {
	return respond(a.access, func(ctx context.Context) (*libraryio.ImportMarkdownFolderOutput, apperrors.ApplicationError) {
		return a.usecases.ImportMarkdownFolder.Execute(ctx, libraryio.ImportMarkdownFolderInput{Path: request.Path, NotebookID: request.NotebookID, CreateNotebook: request.CreateNotebook})
	})
}

func (a *LibraryIOAPI) ExportMarkdownTree(request ExportMarkdownTreeRequest) (*libraryio.ExportMarkdownTreeOutput, error) {
	return respond(a.access, func(ctx context.Context) (*libraryio.ExportMarkdownTreeOutput, apperrors.ApplicationError) {
		return a.usecases.ExportMarkdownTree.Execute(ctx, libraryio.ExportMarkdownTreeInput{Parent: request.Parent, NotebookID: request.NotebookID})
	})
}

func (a *LibraryIOAPI) ExportMarkdownFile(request ExportMarkdownFileRequest) (*libraryio.ExportMarkdownFileOutput, error) {
	return respond(a.access, func(ctx context.Context) (*libraryio.ExportMarkdownFileOutput, apperrors.ApplicationError) {
		return a.usecases.ExportMarkdownFile.Execute(ctx, libraryio.ExportMarkdownFileInput{Path: request.Path, NoteID: request.NoteID})
	})
}
