package wailsadapter

import (
	"context"

	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/usecases/library"
)

func (a *LibraryAPI) AddNotebook(request AddNotebookRequest) error {
	_, err := respond(a.access, func(ctx context.Context) (*library.AddNotebookOutput, apperrors.ApplicationError) {
		return a.usecases.AddNotebook.Execute(ctx, library.AddNotebookInput{Notebook: library.NotebookFields(request)})
	})
	return err
}

func (a *LibraryAPI) RenameNotebook(request RenameNotebookRequest) error {
	_, err := respond(a.access, func(ctx context.Context) (*library.RenameNotebookOutput, apperrors.ApplicationError) {
		return a.usecases.RenameNotebook.Execute(ctx, library.RenameNotebookInput{NotebookID: request.NotebookID, Name: request.Name})
	})
	return err
}

func (a *LibraryAPI) MoveNotebook(request MoveNotebookRequest) error {
	_, err := respond(a.access, func(ctx context.Context) (*library.MoveNotebookOutput, apperrors.ApplicationError) {
		return a.usecases.MoveNotebook.Execute(ctx, library.MoveNotebookInput{NotebookID: request.NotebookID, ParentID: request.ParentID})
	})
	return err
}

func (a *LibraryAPI) DeleteNotebook(request DeleteNotebookRequest) error {
	_, err := respond(a.access, func(ctx context.Context) (*library.DeleteNotebookOutput, apperrors.ApplicationError) {
		return a.usecases.DeleteNotebook.Execute(ctx, library.DeleteNotebookInput{NotebookID: request.NotebookID})
	})
	return err
}

func (a *LibraryAPI) SetNotebookIcon(request SetNotebookIconRequest) error {
	_, err := respond(a.access, func(ctx context.Context) (*library.SetNotebookIconOutput, apperrors.ApplicationError) {
		return a.usecases.SetNotebookIcon.Execute(ctx, library.SetNotebookIconInput{NotebookID: request.NotebookID, Icon: request.Icon})
	})
	return err
}

func (a *LibraryAPI) ReorderNotebook(request ReorderNotebookRequest) (*library.ReorderNotebookOutput, error) {
	return respond(a.access, func(ctx context.Context) (*library.ReorderNotebookOutput, apperrors.ApplicationError) {
		return a.usecases.ReorderNotebook.Execute(ctx, library.ReorderNotebookInput{NotebookID: request.NotebookID, ParentID: request.ParentID, BeforeID: request.BeforeID, AfterID: request.AfterID})
	})
}
