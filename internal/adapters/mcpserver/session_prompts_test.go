package mcpserver_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"dotnote/internal/adapters/mcpserver"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"
)

func TestSessionPromptsWithMCPClient(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	server := mcpserver.New(filepath.Join(t.TempDir(), "missing.sock"), "")
	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	serverSession, err := server.Connect(ctx, serverTransport)
	require.NoError(t, err)
	defer serverSession.Close()
	client := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil)
	session, err := client.Connect(ctx, clientTransport, nil)
	require.NoError(t, err)
	defer session.Close()
	listed, err := session.ListPrompts(ctx, nil)
	require.NoError(t, err)
	require.Len(t, listed.Prompts, 2)
	want := map[string][]string{
		"close_session":  {"one note", "session tag", "secrets", "personal data", "repository and branch", "Ask"},
		"resume_session": {"latest session note", "Before changing", "verified", "secrets", "personal data"},
	}
	for _, prompt := range listed.Prompts {
		checks, ok := want[prompt.Name]
		require.True(t, ok, prompt.Name)
		require.NotEmpty(t, prompt.Description)
		result, err := session.GetPrompt(ctx, &mcp.GetPromptParams{Name: prompt.Name})
		require.NoError(t, err)
		require.Len(t, result.Messages, 1)
		text, ok := result.Messages[0].Content.(*mcp.TextContent)
		require.True(t, ok)
		for _, check := range checks {
			require.Contains(t, text.Text, check)
		}
		delete(want, prompt.Name)
	}
	require.Empty(t, want)
}
