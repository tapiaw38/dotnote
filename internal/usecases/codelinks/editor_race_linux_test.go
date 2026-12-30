package codelinks_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"dotnote/internal/adapters/datasources/profilefiles"
	profilemocks "dotnote/internal/adapters/datasources/profilefiles/mocks"
	"dotnote/internal/adapters/datasources/repositories"
	librarymocks "dotnote/internal/adapters/datasources/repositories/library/mocks"
	"dotnote/internal/adapters/integrations"
	"dotnote/internal/adapters/integrations/codeeditor"
	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	"dotnote/internal/usecases/codelinks"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestOpenRejectsReplacementWhileReadingPreferences(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "file.go")
	outside := filepath.Join(t.TempDir(), "outside.go")
	program := filepath.Join(t.TempDir(), "editor")
	require.NoError(t, os.WriteFile(file, []byte("inside"), 0600))
	require.NoError(t, os.WriteFile(outside, []byte("outside"), 0600))
	require.NoError(t, os.WriteFile(program, []byte("#!/bin/sh\nexit 0\n"), 0700))
	folders, err := profilefiles.EncodeCodeFolders(domain.CodeFolders{"book": root})
	require.NoError(t, err)
	settings, err := profilefiles.EncodeCodeEditor(domain.CodeEditorSettings{Editor: "custom", Command: `"` + program + `" {file}`})
	require.NoError(t, err)
	ctrl := gomock.NewController(t)
	profile := profilemocks.NewMockRepository(ctrl)
	library := librarymocks.NewMockRepository(ctrl)
	library.EXPECT().GetLibrary(gomock.Any()).Return(&domain.Library{Notebooks: []domain.Notebook{{ID: "book"}}}, nil)
	profile.EXPECT().Read(profilefiles.CodeFoldersDocument).Return(folders, nil)
	profile.EXPECT().Read(profilefiles.CodeEditorDocument).DoAndReturn(func(string) ([]byte, error) {
		require.NoError(t, os.Remove(file))
		require.NoError(t, os.Symlink(outside, file))
		return settings, nil
	})
	factory := appcontext.NewFactory(&repositories.Repositories{Profile: profile, Library: library}, &integrations.Integrations{CodeEditor: codeeditor.New()}, appcontext.Config{})
	_, appErr := codelinks.NewEditorUsecase(factory).Open(context.Background(), codelinks.EditorInput{NotebookID: "book", Path: "file.go", Line: 1})
	require.Error(t, appErr)
	require.Equal(t, "code-link:file-missing:not-found", appErr.Code())
	require.NotContains(t, appErr.Message(), root)
}
