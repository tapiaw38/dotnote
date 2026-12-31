package codelinks

import (
	"context"
	"errors"

	"dotnote/internal/adapters/datasources/profilefiles"
	"dotnote/internal/adapters/integrations/codeeditor"
	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

//go:generate mockgen -source=editor.go -destination=mocks/editor_mock.go -package=mocks

type (
	EditorUsecase interface {
		Get(context.Context, EditorInput) (*EditorOutput, apperrors.ApplicationError)
		Set(context.Context, EditorInput) (*EditorOutput, apperrors.ApplicationError)
		Open(context.Context, EditorInput) (*EditorOutput, apperrors.ApplicationError)
	}
	editorUsecase struct{ contextFactory appcontext.Factory }
	EditorInput   struct {
		NotebookID string
		Settings   domain.CodeEditorSettings
		Path       string
		Line       int
	}
	EditorOutput struct {
		Data EditorOutputData `json:"data"`
	}
	EditorOutputData struct {
		Settings  CodeEditorSettingsOutputData `json:"settings"`
		Editors   []string                     `json:"editors"`
		Terminals []string                     `json:"terminals"`
	}
	CodeEditorSettingsOutputData struct {
		Editor   string `json:"editor"`
		Terminal string `json:"terminal"`
		Command  string `json:"command"`
	}
)

func NewEditorUsecase(contextFactory appcontext.Factory) EditorUsecase {
	return &editorUsecase{contextFactory: contextFactory}
}

func (u *editorUsecase) Get(ctx context.Context, input EditorInput) (*EditorOutput, apperrors.ApplicationError) {
	app := u.contextFactory()
	settings, appErr := readEditorSettings(app.Repositories.Profile)
	if appErr != nil {
		return nil, appErr
	}
	return &EditorOutput{Data: editorOutputData(settings, app.Integrations.CodeEditor.Editors(), app.Integrations.CodeEditor.Terminals())}, nil
}

func (u *editorUsecase) Set(ctx context.Context, input EditorInput) (*EditorOutput, apperrors.ApplicationError) {
	app := u.contextFactory()
	if input.Settings.Editor != "" {
		if err := app.Integrations.CodeEditor.Validate(input.Settings); err != nil {
			return nil, apperrors.NewApplicationError(mappings.CodeLinkEditorInvalidError, err)
		}
	}
	encoded, err := profilefiles.EncodeCodeEditor(input.Settings)
	if err != nil {
		return nil, apperrors.NewApplicationError(mappings.CodeLinkFolderWriteError, err)
	}
	if err := app.Repositories.Profile.Write(profilefiles.CodeEditorDocument, encoded); err != nil {
		return nil, apperrors.NewApplicationError(mappings.CodeLinkFolderWriteError, err)
	}
	return &EditorOutput{Data: editorOutputData(input.Settings, app.Integrations.CodeEditor.Editors(), app.Integrations.CodeEditor.Terminals())}, nil
}

func (u *editorUsecase) Open(ctx context.Context, input EditorInput) (*EditorOutput, apperrors.ApplicationError) {
	app := u.contextFactory()
	library, err := app.Repositories.Library.GetLibrary(ctx)
	if err != nil {
		return nil, apperrors.NewApplicationError(mappings.CodeLinkFolderReadError, err)
	}
	if library == nil || !library.HasNotebook(input.NotebookID) {
		return nil, apperrors.NewApplicationError(mappings.CodeLinkNotebookInvalidError, nil)
	}
	link := domain.CodeLink{Path: input.Path, Line: input.Line}
	if err := link.Validate(); err != nil {
		return nil, apperrors.NewApplicationError(mappings.CodeLinkFileInvalidError, nil)
	}
	folder, appErr := u.folder(app, library, input.NotebookID)
	if appErr != nil {
		return nil, appErr
	}
	if folder.Path == "" {
		return nil, apperrors.NewApplicationError(mappings.CodeLinkFolderMissingError, nil)
	}
	file, err := app.Integrations.CodeEditor.Resolve(folder.Path, folder.Linked, link)
	if err != nil {
		return nil, apperrors.NewApplicationError(mappings.CodeLinkFileMissingError, nil)
	}
	settings, appErr := readEditorSettings(app.Repositories.Profile)
	if appErr != nil {
		return nil, appErr
	}
	if err := app.Integrations.CodeEditor.Open(settings, file, input.Line); err != nil {
		if errors.Is(err, codeeditor.ErrCodeFileUnavailable) {
			return nil, apperrors.NewApplicationError(mappings.CodeLinkFileMissingError, nil)
		}
		return nil, apperrors.NewApplicationError(mappings.CodeLinkEditorInvalidError, err)
	}
	return &EditorOutput{Data: editorOutputData(settings, app.Integrations.CodeEditor.Editors(), app.Integrations.CodeEditor.Terminals())}, nil
}

func editorOutputData(settings domain.CodeEditorSettings, editors, terminals []string) EditorOutputData {
	return EditorOutputData{
		Settings:  CodeEditorSettingsOutputData{Editor: settings.Editor, Terminal: settings.Terminal, Command: settings.Command},
		Editors:   editors,
		Terminals: terminals,
	}
}
