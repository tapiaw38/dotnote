package localapi_test

import (
	"context"
	"errors"
	"testing"

	settingsMocks "dotnote/internal/adapters/datasources/localapisettings/mocks"
	"dotnote/internal/adapters/datasources/repositories"
	"dotnote/internal/adapters/integrations"
	secretMocks "dotnote/internal/adapters/integrations/keyring/mocks"
	serverMocks "dotnote/internal/adapters/integrations/localapi/mocks"
	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	"dotnote/internal/usecases/localapi"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestConfigureUsecase_Execute(t *testing.T) {
	failure := errors.New("failed")
	tests := map[string]struct {
		input   localapi.ConfigureInput
		prepare func(*settingsMocks.MockRepository, *serverMocks.MockServer, *secretMocks.MockSecrets)
		code    string
	}{
		"when the port is reserved": {
			input:   localapi.ConfigureInput{Enabled: true, Port: 80},
			prepare: func(*settingsMocks.MockRepository, *serverMocks.MockServer, *secretMocks.MockSecrets) {},
			code:    "api:port:invalid",
		},
		"when the keyring is locked": {
			input: localapi.ConfigureInput{Enabled: true, Port: 2000},
			prepare: func(_ *settingsMocks.MockRepository, server *serverMocks.MockServer, secrets *secretMocks.MockSecrets) {
				server.EXPECT().Token().Return("")
				secrets.EXPECT().Get("token").Return("", failure)
				secrets.EXPECT().Set("token", gomock.Any()).Return(failure)
			},
			code: "api:token:internal",
		},
		"when the port is taken": {
			input: localapi.ConfigureInput{Enabled: true, Port: 2000},
			prepare: func(settings *settingsMocks.MockRepository, server *serverMocks.MockServer, _ *secretMocks.MockSecrets) {
				server.EXPECT().Token().Return("t")
				server.EXPECT().Stop().Return(nil)
				settings.EXPECT().Save(domain.LocalAPISettings{Enabled: true, Port: 2000}).Return(nil)
				server.EXPECT().SetReadOnly(false)
				server.EXPECT().Start(2000).Return(failure)
			},
			code: "api:listen:internal",
		},
		"when the settings cannot be saved": {
			input: localapi.ConfigureInput{Port: 2000},
			prepare: func(settings *settingsMocks.MockRepository, server *serverMocks.MockServer, _ *secretMocks.MockSecrets) {
				server.EXPECT().Stop().Return(nil)
				settings.EXPECT().Save(domain.LocalAPISettings{Port: 2000}).Return(failure)
			},
			code: "api:settings:internal",
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			settings, server, secrets := settingsMocks.NewMockRepository(ctrl), serverMocks.NewMockServer(ctrl), secretMocks.NewMockSecrets(ctrl)
			tc.prepare(settings, server, secrets)
			factory := appcontext.NewFactory(&repositories.Repositories{LocalAPI: settings}, &integrations.Integrations{LocalAPI: server, LocalAPISecrets: secrets}, appcontext.Config{})

			_, err := localapi.NewConfigureUsecase(factory).Execute(context.Background(), tc.input)

			if assert.NotNil(t, err) {
				assert.Equal(t, tc.code, err.Code())
			}
		})
	}
}
