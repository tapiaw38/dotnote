package terminal_test

import (
	"context"
	"errors"
	"testing"

	"dotnote/internal/adapters/datasources/repositories"
	"dotnote/internal/adapters/datasources/terminalsettings"
	settingsmocks "dotnote/internal/adapters/datasources/terminalsettings/mocks"
	"dotnote/internal/platform/appcontext"
	"dotnote/internal/usecases/terminal"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestSettingsDefaultAndPersistence(t *testing.T) {
	repo := terminalsettings.New(t.TempDir())
	factory := appcontext.NewFactory(&repositories.Repositories{Terminal: repo}, nil, appcontext.Config{})
	usecases := terminal.NewUsecases(factory)
	ctx := context.Background()
	state, err := usecases.GetState.Execute(ctx, terminal.GetStateInput{})
	require.Nil(t, err)
	require.False(t, state.Data.Enabled)
	for _, enabled := range []bool{true, false} {
		result, err := usecases.Configure.Execute(ctx, terminal.ConfigureInput{Enabled: enabled})
		require.Nil(t, err)
		require.Equal(t, enabled, result.Data.Enabled)
		state, err := usecases.GetState.Execute(ctx, terminal.GetStateInput{})
		require.Nil(t, err)
		require.Equal(t, enabled, state.Data.Enabled)
	}
}

func TestSettingsErrorsFailClosed(t *testing.T) {
	settings := settingsmocks.NewMockRepository(gomock.NewController(t))
	settings.EXPECT().Load().Return(false, errors.New("read failure"))
	settings.EXPECT().Save(true).Return(errors.New("write failure"))
	factory := appcontext.NewFactory(&repositories.Repositories{Terminal: settings}, nil, appcontext.Config{})
	usecases := terminal.NewUsecases(factory)
	state, readErr := usecases.GetState.Execute(context.Background(), terminal.GetStateInput{})
	require.Nil(t, state)
	require.NotNil(t, readErr)
	result, writeErr := usecases.Configure.Execute(context.Background(), terminal.ConfigureInput{Enabled: true})
	require.Nil(t, result)
	require.NotNil(t, writeErr)
}
