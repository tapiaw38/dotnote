//go:build !android && !ios

package wailsadapter

import (
	"context"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/usecases/foldersync"
)

type (
	FolderSyncAPI struct {
		usecases foldersync.Usecases
		access   *profileAccess
	}

	EnableRequest struct {
		Folder     string   `json:"folder"`
		NotebookID string   `json:"notebookId"`
		Only       []string `json:"only"`
	}

	DisableRequest struct {
		NotebookID string `json:"notebookId"`
	}

	CheckRelinkRequest struct {
		NotebookID string `json:"notebookId"`
		Folder     string `json:"folder"`
	}

	RelinkRequest struct {
		NotebookID string `json:"notebookId"`
		Folder     string `json:"folder"`
	}

	SuggestFolderRequest struct {
		NotebookID string `json:"notebookId"`
	}

	RecreateFileRequest struct {
		NotebookID string `json:"notebookId"`
		NoteID     string `json:"noteId"`
	}

	SkipNoteRequest struct {
		NotebookID string `json:"notebookId"`
		NoteID     string `json:"noteId"`
	}
)

func NewFolderSyncAPI(usecases foldersync.Usecases) *FolderSyncAPI {
	return newFolderSyncAPI(usecases, &profileAccess{})
}

func newFolderSyncAPI(usecases foldersync.Usecases, access *profileAccess) *FolderSyncAPI {
	return &FolderSyncAPI{usecases: usecases, access: access}
}

func (a *FolderSyncAPI) Enable(request EnableRequest) (*foldersync.EnableOutput, error) {
	return respond(a.access, func(ctx context.Context) (*foldersync.EnableOutput, apperrors.ApplicationError) {
		return a.usecases.Enable.Execute(ctx, foldersync.EnableInput{Folder: request.Folder, NotebookID: request.NotebookID, Only: request.Only})
	})
}

func (a *FolderSyncAPI) Disable(request DisableRequest) (*foldersync.DisableOutput, error) {
	return respond(a.access, func(ctx context.Context) (*foldersync.DisableOutput, apperrors.ApplicationError) {
		return a.usecases.Disable.Execute(ctx, foldersync.DisableInput{NotebookID: request.NotebookID})
	})
}

func (a *FolderSyncAPI) Status() (*foldersync.StatusOutput, error) {
	return respond(a.access, func(ctx context.Context) (*foldersync.StatusOutput, apperrors.ApplicationError) {
		return a.usecases.Status.Execute(ctx, foldersync.StatusInput{})
	})
}

func (a *FolderSyncAPI) CheckRelink(request CheckRelinkRequest) (*foldersync.CheckRelinkOutput, error) {
	return respond(a.access, func(ctx context.Context) (*foldersync.CheckRelinkOutput, apperrors.ApplicationError) {
		return a.usecases.CheckRelink.Execute(ctx, foldersync.CheckRelinkInput{NotebookID: request.NotebookID, Folder: request.Folder})
	})
}

func (a *FolderSyncAPI) Relink(request RelinkRequest) (*foldersync.RelinkOutput, error) {
	return respond(a.access, func(ctx context.Context) (*foldersync.RelinkOutput, apperrors.ApplicationError) {
		return a.usecases.Relink.Execute(ctx, foldersync.RelinkInput{NotebookID: request.NotebookID, Folder: request.Folder})
	})
}

func (a *FolderSyncAPI) Suggest(request SuggestFolderRequest) (*foldersync.SuggestOutput, error) {
	return respond(a.access, func(ctx context.Context) (*foldersync.SuggestOutput, apperrors.ApplicationError) {
		return a.usecases.Suggest.Execute(ctx, foldersync.SuggestInput{NotebookID: request.NotebookID})
	})
}

func (a *FolderSyncAPI) RecreateFile(request RecreateFileRequest) (*foldersync.RecreateFileOutput, error) {
	return respond(a.access, func(ctx context.Context) (*foldersync.RecreateFileOutput, apperrors.ApplicationError) {
		return a.usecases.RecreateFile.Execute(ctx, foldersync.RecreateFileInput{NotebookID: request.NotebookID, NoteID: request.NoteID})
	})
}

func (a *FolderSyncAPI) SkipNote(request SkipNoteRequest) (*foldersync.SkipNoteOutput, error) {
	return respond(a.access, func(ctx context.Context) (*foldersync.SkipNoteOutput, apperrors.ApplicationError) {
		return a.usecases.SkipNote.Execute(ctx, foldersync.SkipNoteInput{NotebookID: request.NotebookID, NoteID: request.NoteID})
	})
}

func (a *FolderSyncAPI) SyncNow() error {
	_, err := respond(a.access, func(ctx context.Context) (*foldersync.SyncNowOutput, apperrors.ApplicationError) {
		return a.usecases.SyncNow.Execute(ctx, foldersync.SyncNowInput{})
	})
	return err
}
