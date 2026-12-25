package agentunix

import (
	"context"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/unixsocket"
	"dotnote/internal/usecases/agent"
	"dotnote/internal/usecases/agent/mocks"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestSocketPathKeepsProfileLocationWhenItFits(t *testing.T) {
	profile := filepath.Join(os.TempDir(), "dn-short")

	assert.Equal(t, filepath.Join(profile, "agent-bridge", "mcp.sock"), SocketPath(profile))
}

func TestServerServesSessionsWhenProfilePathIsTooLong(t *testing.T) {
	profile := filepath.Join(t.TempDir(), strings.Repeat("long-profile-", 12))
	ctrl := gomock.NewController(t)
	openSession := mocks.NewMockOpenSessionUsecase(ctrl)
	closeSession := mocks.NewMockCloseSessionUsecase(ctrl)
	closed := make(chan string, 1)
	openSession.EXPECT().Execute(gomock.Any(), gomock.Any()).Return(&agent.OpenSessionOutput{Data: "session"}, nil)
	closeSession.EXPECT().Execute(gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ context.Context, input agent.CloseSessionInput) (*agent.CloseSessionOutput, apperrors.ApplicationError) {
			closed <- input.SessionID
			return &agent.CloseSessionOutput{}, nil
		})
	server := New(profile)
	server.SetUsecases(agent.Usecases{OpenSession: openSession, CloseSession: closeSession})
	t.Cleanup(func() {
		server.Stop()
		_ = os.RemoveAll(filepath.Dir(server.Path()))
	})

	require.NoError(t, server.Start())

	conn, err := net.Dial("unix", server.Path())
	require.NoError(t, err)
	require.NoError(t, conn.Close())
	select {
	case session := <-closed:
		assert.Equal(t, "session", session)
	case <-time.After(5 * time.Second):
		t.Fatal("the server did not close the session")
	}
}

func TestSocketPathMovesToTempWhenProfileIsTooLong(t *testing.T) {
	profile := filepath.Join(os.TempDir(), strings.Repeat("long-profile-", 12))

	path := SocketPath(profile)

	assert.Less(t, len(path), unixsocket.MaxPathLength)
	assert.Equal(t, os.TempDir(), filepath.Dir(filepath.Dir(path)))
	assert.Equal(t, "mcp.sock", filepath.Base(path))
	assert.Equal(t, path, SocketPath(profile))
	assert.NotEqual(t, path, SocketPath(profile+"-other"))
}
