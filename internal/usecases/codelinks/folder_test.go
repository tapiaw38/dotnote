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

func folderUsecase(t *testing.T, stored domain.CodeFolders) (codelinks.FolderUsecase, *profilemocks.MockRepository) {
	t.Helper()
	ctrl := gomock.NewController(t)
	parent := "parent"
	library := librarymocks.NewMockRepository(ctrl)
	library.EXPECT().GetLibrary(gomock.Any()).Return(&domain.Library{Notebooks: []domain.Notebook{{ID: parent}, {ID: "child", ParentID: &parent}}}, nil).AnyTimes()
	raw, err := profilefiles.EncodeCodeFolders(stored)
	require.NoError(t, err)
	profile := profilemocks.NewMockRepository(ctrl)
	profile.EXPECT().Read(profilefiles.CodeFoldersDocument).Return(raw, nil).AnyTimes()
	factory := appcontext.NewFactory(&repositories.Repositories{Library: library, Profile: profile}, &integrations.Integrations{CodeEditor: codeeditor.New()}, appcontext.Config{})
	return codelinks.NewFolderUsecase(factory), profile
}

func TestSetFolderRejectsUnusableFoldersWithoutSaving(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	file := filepath.Join(home, "file.txt")
	require.NoError(t, os.WriteFile(file, nil, 0o600))
	cases := map[string]string{
		"missing folder": filepath.Join(home, "missing"),
		"file":           file,
		"home folder":    home,
		"drive root":     filepath.VolumeName(home) + string(filepath.Separator),
	}
	for name, folder := range cases {
		t.Run(name, func(t *testing.T) {
			usecase, _ := folderUsecase(t, domain.CodeFolders{})
			_, err := usecase.Set(context.Background(), codelinks.FolderInput{NotebookID: "child", Folder: folder})
			require.Error(t, err)
			require.Equal(t, "code-link:folder:invalid", err.Code())
			require.NotContains(t, err.Message(), home)
		})
	}
}

func TestSetFolderReplacesAWrongChoice(t *testing.T) {
	folder := t.TempDir()
	usecase, profile := folderUsecase(t, domain.CodeFolders{"child": "/wrong"})
	expected, err := profilefiles.EncodeCodeFolders(domain.CodeFolders{"child": folder})
	require.NoError(t, err)
	profile.EXPECT().Write(profilefiles.CodeFoldersDocument, expected).Return(nil)
	output, appErr := usecase.Set(context.Background(), codelinks.FolderInput{NotebookID: "child", Folder: folder})
	require.NoError(t, appErr)
	require.Equal(t, codelinks.FolderOutputData{Folder: folder}, output.Data)
}

func TestClearingAFolderFallsBackToTheParent(t *testing.T) {
	usecase, profile := folderUsecase(t, domain.CodeFolders{"child": "/wrong", "parent": "/parent"})
	expected, err := profilefiles.EncodeCodeFolders(domain.CodeFolders{"parent": "/parent"})
	require.NoError(t, err)
	profile.EXPECT().Write(profilefiles.CodeFoldersDocument, expected).Return(nil)
	output, appErr := usecase.Set(context.Background(), codelinks.FolderInput{NotebookID: "child"})
	require.NoError(t, appErr)
	require.Equal(t, codelinks.FolderOutputData{Folder: "/parent", Inherited: true}, output.Data)
}
