package codelinks

import (
	"context"
	"dotnote/internal/adapters/datasources/profilefiles"
	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

//go:generate mockgen -source=folder.go -destination=mocks/folder_mock.go -package=mocks

type (
	FolderUsecase interface {
		Get(context.Context, FolderInput) (*FolderOutput, apperrors.ApplicationError)
		Set(context.Context, FolderInput) (*FolderOutput, apperrors.ApplicationError)
	}
	folderUsecase struct{ contextFactory appcontext.Factory }
	FolderInput   struct {
		NotebookID string
		Folder     string
	}
	FolderOutput struct {
		Data FolderOutputData `json:"data"`
	}
	FolderOutputData struct {
		Folder    string `json:"folder"`
		Linked    bool   `json:"linked"`
		Inherited bool   `json:"inherited"`
	}
)

func NewFolderUsecase(contextFactory appcontext.Factory) FolderUsecase {
	return &folderUsecase{contextFactory: contextFactory}
}

func (u *folderUsecase) Get(ctx context.Context, input FolderInput) (*FolderOutput, apperrors.ApplicationError) {
	return u.execute(ctx, input, false)
}

func (u *folderUsecase) Set(ctx context.Context, input FolderInput) (*FolderOutput, apperrors.ApplicationError) {
	return u.execute(ctx, input, true)
}

func (u *folderUsecase) execute(ctx context.Context, input FolderInput, save bool) (*FolderOutput, apperrors.ApplicationError) {
	app := u.contextFactory()
	library, err := app.Repositories.Library.GetLibrary(ctx)
	if err != nil {
		return nil, apperrors.Wrap(mappings.CodeLinkFolderReadError, err)
	}
	if library == nil || !library.HasNotebook(input.NotebookID) {
		return nil, apperrors.NewApplicationError(mappings.CodeLinkNotebookInvalidError, nil)
	}
	raw, err := app.Repositories.Profile.Read(profilefiles.CodeFoldersDocument)
	if err != nil {
		return nil, apperrors.NewApplicationError(mappings.CodeLinkFolderReadError, err)
	}
	folders, err := profilefiles.DecodeCodeFolders(raw)
	if err != nil {
		return nil, apperrors.NewApplicationError(mappings.CodeLinkFolderReadError, err)
	}
	if save {
		if input.Folder != "" && app.Integrations.CodeEditor.ValidateFolder(input.Folder) != nil {
			return nil, apperrors.NewApplicationError(mappings.CodeLinkFolderInvalidError, nil)
		}
		folders.Set(input.NotebookID, input.Folder)
		encoded, encodeErr := profilefiles.EncodeCodeFolders(folders)
		if encodeErr != nil {
			return nil, apperrors.NewApplicationError(mappings.CodeLinkFolderWriteError, encodeErr)
		}
		if err := app.Repositories.Profile.Write(profilefiles.CodeFoldersDocument, encoded); err != nil {
			return nil, apperrors.NewApplicationError(mappings.CodeLinkFolderWriteError, err)
		}
	}
	var linked []domain.FolderBinding
	if app.FolderSync != nil {
		linked = app.FolderSync.Status()
	}
	selection := folders.SelectForNotebook(library, input.NotebookID, linked)
	return &FolderOutput{Data: FolderOutputData{
		Folder:    selection.Path,
		Linked:    selection.Linked,
		Inherited: selection.Path != "" && selection.NotebookID != input.NotebookID,
	}}, nil
}
