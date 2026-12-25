package shortcuts_test

import (
	"context"
	"errors"
	"testing"

	"dotnote/internal/adapters/globalshortcuts"
	"dotnote/internal/adapters/integrations"
	"dotnote/internal/adapters/integrations/globalhotkeys/mocks"
	"dotnote/internal/platform/appcontext"
	"dotnote/internal/usecases/shortcuts"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestUsecases(t *testing.T) {
	tests := map[string]struct {
		err  error
		code string
	}{
		"when the portal registers":   {},
		"when the registration fails": {err: errors.New("no portal"), code: "shortcut:register:internal"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			registrar := mocks.NewMockRegistrar(gomock.NewController(t))
			registrar.EXPECT().Status().Return(globalshortcuts.Status{Available: true})
			registrar.EXPECT().Register(gomock.Any(), "a", "b").Return(globalshortcuts.Status{}, tc.err)
			usecases := shortcuts.NewUsecases(appcontext.NewFactory(nil, &integrations.Integrations{Shortcuts: registrar}, appcontext.Config{}))

			status, err := usecases.GetStatus.Execute(context.Background(), shortcuts.GetStatusInput{})
			assert.Nil(t, err)
			assert.True(t, status.Data.Available)

			_, err = usecases.Register.Execute(context.Background(), shortcuts.RegisterInput{ShowHide: "a", QuickNote: "b"})
			if tc.code == "" {
				assert.Nil(t, err)
				return
			}
			assert.Equal(t, tc.code, err.Code())
		})
	}
}
