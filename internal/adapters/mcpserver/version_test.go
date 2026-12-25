package mcpserver_test

import (
	"context"
	"testing"
	"time"

	"dotnote/internal/adapters/mcpserver"
	"dotnote/internal/platform/version"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestServerReportsTheBuildVersion(t *testing.T) {
	previous := version.Version
	version.Version = "1.2.3"
	t.Cleanup(func() { version.Version = previous })
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	serverSide, clientSide := mcp.NewInMemoryTransports()
	serverSession, err := mcpserver.New("unused", "").Connect(ctx, serverSide)
	require.NoError(t, err)
	defer serverSession.Close()
	session, err := mcp.NewClient(&mcp.Implementation{Name: "agent", Version: "1"}, nil).Connect(ctx, clientSide, nil)
	require.NoError(t, err)
	defer session.Close()

	assert.Equal(t, "1.2.3", session.InitializeResult().ServerInfo.Version)
}
