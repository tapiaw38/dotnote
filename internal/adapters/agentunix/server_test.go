package agentunix

import (
	"context"
	"encoding/json"
	"net"
	"os"
	"strings"
	"testing"

	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"dotnote/internal/platform/unixsocket"
	"dotnote/internal/usecases/agent"
	"dotnote/internal/usecases/agent/mocks"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func startServer(t *testing.T, profile string, calls func(*mocks.MockCallToolUsecase)) *Server {
	t.Helper()
	ctrl := gomock.NewController(t)
	openSession := mocks.NewMockOpenSessionUsecase(ctrl)
	closeSession := mocks.NewMockCloseSessionUsecase(ctrl)
	callTool := mocks.NewMockCallToolUsecase(ctrl)
	openSession.EXPECT().Execute(gomock.Any(), gomock.Any()).Return(&agent.OpenSessionOutput{Data: "session"}, nil).AnyTimes()
	closeSession.EXPECT().Execute(gomock.Any(), gomock.Any()).Return(&agent.CloseSessionOutput{}, nil).AnyTimes()
	calls(callTool)
	server := New(profile)
	server.SetUsecases(agent.Usecases{OpenSession: openSession, CloseSession: closeSession, CallTool: callTool})
	require.NoError(t, server.Start())
	t.Cleanup(server.Stop)
	return server
}

func shortProfile(t *testing.T) string {
	t.Helper()
	profile, err := os.MkdirTemp("", "dn")
	require.NoError(t, err)
	t.Cleanup(func() { _ = os.RemoveAll(profile) })
	return profile
}

func TestServerExplainsARequestThatIsTooLarge(t *testing.T) {
	envelope := len(`{"id":1,"input":{"text":""},"tool":"t"}` + "\n")
	tests := map[string]struct {
		size  int
		error string
	}{
		"when it fits exactly":   {size: maxRequest - envelope},
		"when it is a byte over": {size: maxRequest - envelope + 1, error: mappings.AgentRequestSizeInvalidError.Message},
		"when it is far larger":  {size: 4 * maxRequest, error: mappings.AgentRequestSizeInvalidError.Message},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			server := startServer(t, shortProfile(t), func(callTool *mocks.MockCallToolUsecase) {
				callTool.EXPECT().Execute(gomock.Any(), gomock.Any()).DoAndReturn(
					func(_ context.Context, input agent.CallToolInput) (*agent.CallToolOutput, apperrors.ApplicationError) {
						return &agent.CallToolOutput{Data: input.Tool}, nil
					}).AnyTimes()
			})
			conn, err := net.Dial("unix", server.Path())
			require.NoError(t, err)
			defer conn.Close()
			encoder, decoder := json.NewEncoder(conn), json.NewDecoder(conn)
			exchange := func(id int, text string) map[string]any {
				t.Helper()
				require.NoError(t, encoder.Encode(map[string]any{"id": id, "tool": "t", "input": map[string]any{"text": text}}))
				var response map[string]any
				require.NoError(t, decoder.Decode(&response))
				return response
			}

			response := exchange(1, strings.Repeat("x", tc.size))

			if tc.error != "" {
				assert.Equal(t, tc.error, response["error"])
			} else {
				assert.Equal(t, "t", response["result"])
			}
			assert.Equal(t, "t", exchange(2, "")["result"], "the connection survives")
		})
	}
}

func TestStopOnlyRemovesItsOwnSocket(t *testing.T) {
	profile := shortProfile(t)
	first := startServer(t, profile, func(*mocks.MockCallToolUsecase) {})

	second := New(profile)
	require.ErrorIs(t, second.Start(), unixsocket.ErrListening)
	second.Stop()

	conn, err := net.Dial("unix", first.Path())
	require.NoError(t, err, "another instance closing keeps the bridge reachable")
	require.NoError(t, conn.Close())

	first.Stop()
	assert.NoFileExists(t, first.Path())
	require.NoError(t, first.Start())
}
