package mcpserver_test

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"dotnote/internal/adapters/mcpserver"
	"dotnote/internal/domain"
	"dotnote/internal/platform/bootstrap"
	"dotnote/internal/platform/config"
	"dotnote/internal/usecases/agent"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"
)

func TestFolderLinkOverMCP(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	base, err := os.MkdirTemp("", "dn")
	require.NoError(t, err)
	defer os.RemoveAll(base)
	base, err = filepath.EvalSymlinks(base)
	require.NoError(t, err)
	home, profile := filepath.Join(base, "h"), filepath.Join(base, "p")
	project := filepath.Join(home, "project")
	for _, dir := range []string{project, profile, filepath.Join(home, ".config")} {
		require.NoError(t, os.MkdirAll(dir, 0700))
	}
	require.NoError(t, os.WriteFile(filepath.Join(project, "design.md"), []byte("# Design\n"), 0600))
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("XDG_DATA_HOME", "")
	app := bootstrap.New(config.Profile{Dir: profile})
	defer func() { _ = app.Close() }()
	book := "b0000000-0000-4000-8000-000000000001"
	require.NoError(t, testLibrary(app).AddNotebook(domain.Notebook{ID: book, Name: "dotnote"}))
	configure := func(proposals, direct bool) {
		t.Helper()
		_, err := app.Usecases.Agent.Configure.Execute(context.Background(), agent.ConfigureInput{Enabled: true, Books: []string{book}, AllowProposals: proposals, DirectWrite: direct})
		require.Nil(t, err)
	}
	configure(false, false)
	defer app.AgentSocket.Stop()

	server := mcpserver.New(app.Agents.Get().SocketPath, "")
	serverIn, toServer := io.Pipe()
	serverOut, toClient := io.Pipe()
	defer toServer.Close()
	defer toClient.Close()
	go func() { _ = server.RunTransport(ctx, &mcp.IOTransport{Reader: serverIn, Writer: toClient}) }()
	session, err := mcp.NewClient(&mcp.Implementation{Name: "agent", Version: "1"}, nil).Connect(ctx, &mcp.IOTransport{Reader: serverOut, Writer: toServer}, nil)
	require.NoError(t, err)
	defer session.Close()

	call := func(name string, args map[string]any) (map[string]any, string) {
		t.Helper()
		result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: args})
		if err != nil {
			return nil, err.Error()
		}
		require.NotEmpty(t, result.Content)
		text := result.Content[0].(*mcp.TextContent).Text
		if result.IsError {
			return nil, text
		}
		var out map[string]any
		require.NoError(t, json.Unmarshal([]byte(text), &out))
		return out, ""
	}
	request := func(folder string) map[string]any {
		return map[string]any{"folder": folder, "parentNotebookId": book, "name": "specs"}
	}
	_, failure := call("propose_link_folder", request(project))
	require.Contains(t, failure, "read-only")
	configure(true, true)
	for folder, message := range map[string]string{
		"project":                      "absolute",
		filepath.Join(base, "missing"): "does not exist",
		filepath.VolumeName(base) + string(filepath.Separator): "home folder",
		home:                                "home folder",
		filepath.Join(home, ".config"):      "Hidden",
		profile:                             "own data",
		filepath.Join(project, "design.md"): "regular folder",
	} {
		_, failure = call("propose_link_folder", request(folder))
		require.Contains(t, failure, message, folder)
	}
	_, failure = call("propose_link_folder", map[string]any{"folder": project, "notebookId": "not-shared"})
	require.Contains(t, failure, "permitted scope")
	queued, failure := call("propose_link_folder", request(project))
	require.Empty(t, failure)
	require.Equal(t, "pending", queued["status"])
	id := queued["proposalId"].(string)
	status, _ := call("proposal_status", map[string]any{"proposalId": id})
	require.Equal(t, "pending", status["status"])

	_, err = app.Agents.Approve(id)
	require.NoError(t, err)
	status, _ = call("proposal_status", map[string]any{"proposalId": id})
	require.Equal(t, "approved", status["status"])
	linked := status["notebookId"].(string)
	listed, _ := call("list_notebooks", map[string]any{})
	require.Equal(t, []any{linked}, listed["linkedNotebookIds"])
	found, _ := call("search_notes", map[string]any{"notebookId": linked})
	note := found["notes"].([]any)[0].(map[string]any)["id"].(string)
	read, _ := call("read_note", map[string]any{"noteId": note})
	synced, failure := call("sync_note", map[string]any{"noteId": note, "version": read["version"]})
	require.Empty(t, failure)
	require.Equal(t, "design.md", synced["relativePath"])
	_, failure = call("propose_link_folder", request(project))
	require.NotEmpty(t, failure)
}
