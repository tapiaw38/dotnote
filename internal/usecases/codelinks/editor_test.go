package codelinks_test

import (
	"context"
	"errors"
	"testing"

	"dotnote/internal/adapters/datasources/profilefiles/mocks"
	"dotnote/internal/adapters/datasources/repositories"
	"dotnote/internal/adapters/integrations"
	"dotnote/internal/adapters/integrations/codeeditor"
	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	"dotnote/internal/usecases/codelinks"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

type rejectingEditor struct{}

func (rejectingEditor) Editors() []string   { return []string{"code"} }
func (rejectingEditor) Terminals() []string { return nil }
func (rejectingEditor) Validate(domain.CodeEditorSettings) error {
	return codeeditor.ErrEditorConfiguration
}
func (rejectingEditor) ValidateFolder(string) error { return codeeditor.ErrCodeFileUnavailable }
func (rejectingEditor) Resolve(string, bool, domain.CodeLink) (*codeeditor.ResolvedFile, error) {
	return nil, nil
}
func (rejectingEditor) Open(domain.CodeEditorSettings, *codeeditor.ResolvedFile, int) error {
	return nil
}

func TestSetRejectsInvalidEditorWithoutSaving(t *testing.T) {
	profile := mocks.NewMockRepository(gomock.NewController(t))
	factory := appcontext.NewFactory(&repositories.Repositories{Profile: profile}, &integrations.Integrations{CodeEditor: rejectingEditor{}}, appcontext.Config{})
	usecase := codelinks.NewEditorUsecase(factory)
	_, err := usecase.Set(context.Background(), codelinks.EditorInput{Settings: domain.CodeEditorSettings{Editor: "custom", Command: "missing {file}"}})
	require.Error(t, err)
	require.Equal(t, "code-link:editor:invalid", err.Code())
}

func TestSetRejectsShellWithoutSaving(t *testing.T) {
	profile := mocks.NewMockRepository(gomock.NewController(t))
	factory := appcontext.NewFactory(&repositories.Repositories{Profile: profile}, &integrations.Integrations{CodeEditor: codeeditor.New()}, appcontext.Config{})
	_, err := codelinks.NewEditorUsecase(factory).Set(context.Background(), codelinks.EditorInput{Settings: domain.CodeEditorSettings{Editor: "custom", Command: `"/bin/sh" -c "touch {file}"`}})
	require.Error(t, err)
	require.Equal(t, "code-link:editor:invalid", err.Code())
	require.Contains(t, err.Message(), "shells")
	require.NotContains(t, err.Message(), "/bin/sh")
}

func TestSetSavesValidEditorSettings(t *testing.T) {
	profile := mocks.NewMockRepository(gomock.NewController(t))
	profile.EXPECT().Write("code-editor.json", []byte(`{"editor":"code","terminal":"","command":""}`)).Return(nil)
	factory := appcontext.NewFactory(&repositories.Repositories{Profile: profile}, &integrations.Integrations{CodeEditor: acceptingEditor{}}, appcontext.Config{})
	output, err := codelinks.NewEditorUsecase(factory).Set(context.Background(), codelinks.EditorInput{Settings: domain.CodeEditorSettings{Editor: "code"}})
	require.NoError(t, err)
	require.Equal(t, "code", output.Data.Settings.Editor)
}

func TestSetClearsTheEditorAndKeepsTheOtherChoices(t *testing.T) {
	profile := mocks.NewMockRepository(gomock.NewController(t))
	profile.EXPECT().Write("code-editor.json", []byte(`{"editor":"","terminal":"kitty","command":"zed {file}"}`)).Return(nil)
	factory := appcontext.NewFactory(&repositories.Repositories{Profile: profile}, &integrations.Integrations{CodeEditor: rejectingEditor{}}, appcontext.Config{})
	output, err := codelinks.NewEditorUsecase(factory).Set(context.Background(), codelinks.EditorInput{Settings: domain.CodeEditorSettings{Terminal: "kitty", Command: "zed {file}"}})
	require.NoError(t, err)
	require.Empty(t, output.Data.Settings.Editor)
}

type acceptingEditor struct{}

func (acceptingEditor) Editors() []string                        { return []string{"code"} }
func (acceptingEditor) Terminals() []string                      { return nil }
func (acceptingEditor) Validate(domain.CodeEditorSettings) error { return nil }
func (acceptingEditor) ValidateFolder(string) error              { return nil }
func (acceptingEditor) Resolve(string, bool, domain.CodeLink) (*codeeditor.ResolvedFile, error) {
	return nil, errors.New("unused")
}
func (acceptingEditor) Open(domain.CodeEditorSettings, *codeeditor.ResolvedFile, int) error {
	return nil
}
