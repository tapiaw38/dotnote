package codelinks

import (
	"dotnote/internal/adapters/datasources/profilefiles"
	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

func readEditorSettings(repository profilefiles.Repository) (domain.CodeEditorSettings, apperrors.ApplicationError) {
	raw, err := repository.Read(profilefiles.CodeEditorDocument)
	if err != nil {
		return domain.CodeEditorSettings{}, apperrors.NewApplicationError(mappings.CodeLinkFolderReadError, err)
	}
	settings, err := profilefiles.DecodeCodeEditor(raw)
	if err != nil {
		return domain.CodeEditorSettings{}, apperrors.NewApplicationError(mappings.CodeLinkFolderReadError, err)
	}
	return settings, nil
}

func (u *editorUsecase) folder(app *appcontext.Context, library *domain.Library, notebookID string) (domain.CodeFolderSelection, apperrors.ApplicationError) {
	raw, err := app.Repositories.Profile.Read(profilefiles.CodeFoldersDocument)
	if err != nil {
		return domain.CodeFolderSelection{}, apperrors.NewApplicationError(mappings.CodeLinkFolderReadError, err)
	}
	folders, err := profilefiles.DecodeCodeFolders(raw)
	if err != nil {
		return domain.CodeFolderSelection{}, apperrors.NewApplicationError(mappings.CodeLinkFolderReadError, err)
	}
	var linked []domain.FolderBinding
	if app.FolderSync != nil {
		linked = app.FolderSync.Status()
	}
	return folders.SelectForNotebook(library, notebookID, linked), nil
}
