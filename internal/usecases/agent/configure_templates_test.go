package agent_test

import (
	"context"
	"testing"

	"dotnote/internal/adapters/integrations"
	socketMocks "dotnote/internal/adapters/integrations/agentsocket/mocks"
	"dotnote/internal/platform/appcontext"
	"dotnote/internal/usecases/agent"
	"dotnote/internal/usecases/agent/bridge"
	"dotnote/internal/usecases/agent/bridge/mocks"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestConfigurePassesCustomTemplateSetting(t *testing.T) {
	for name, value := range map[string]bool{"enable": true, "disable": false} {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			engine := mocks.NewMockEngine(ctrl)
			socket := socketMocks.NewMockSocket(ctrl)
			engine.EXPECT().Configure(false, []string{"b"}, true, nil, true, value).Return(bridge.State{}, nil)
			socket.EXPECT().Stop()
			engine.EXPECT().Emit()
			engine.EXPECT().Get().Return(bridge.State{ShareCustomTemplates: value})
			factory := appcontext.NewFactory(nil, &integrations.Integrations{AgentSocket: socket}, appcontext.Config{}, appcontext.WithAgent(engine))
			output, err := agent.NewConfigureUsecase(factory).Execute(context.Background(), agent.ConfigureInput{Books: []string{"b"}, AllowProposals: true, DirectWrite: true, ShareCustomTemplates: &value})
			require.Nil(t, err)
			assert.Equal(t, value, output.Data.ShareCustomTemplates)
		})
	}
}
