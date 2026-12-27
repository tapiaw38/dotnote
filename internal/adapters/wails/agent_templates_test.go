package wailsadapter

import (
	"testing"

	"dotnote/internal/usecases/agent"
	"dotnote/internal/usecases/agent/mocks"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestConfigureMapsCustomTemplateSetting(t *testing.T) {
	for name, value := range map[string]bool{"enable": true, "disable": false} {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			usecase := mocks.NewMockConfigureUsecase(ctrl)
			input := agent.ConfigureInput{Enabled: true, Books: []string{"b"}, AllowProposals: true, ShareCustomTemplates: &value}
			usecase.EXPECT().Execute(gomock.Any(), input).Return(&agent.ConfigureOutput{Data: agent.StateOutputData{ShareCustomTemplates: value}}, nil)
			api := NewAgentAPI(agent.Usecases{Configure: usecase})
			output, err := api.Configure(ConfigureAgentRequest{Enabled: true, Books: []string{"b"}, AllowProposals: true, ShareCustomTemplates: &value})
			require.NoError(t, err)
			assert.Equal(t, value, output.Data.ShareCustomTemplates)
		})
	}
}
