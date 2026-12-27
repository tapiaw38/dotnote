package mcpserver_test

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"dotnote/internal/adapters/agentunix"
	"dotnote/internal/adapters/integrations"
	"dotnote/internal/adapters/mcpserver"
	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	"dotnote/internal/usecases/agent"
	"dotnote/internal/usecases/agent/bridge"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"
)

type integrationLibrary struct{ value domain.Library }

func (l *integrationLibrary) Load() (*domain.Library, error) {
	b, _ := json.Marshal(l.value)
	var c domain.Library
	_ = json.Unmarshal(b, &c)
	return &c, nil
}
func (l *integrationLibrary) Update(fn func(*domain.Library) error) error {
	c, _ := l.Load()
	if e := fn(c); e != nil {
		return e
	}
	l.value = *c
	return nil
}

type integrationSettings struct{ value bridge.Settings }

func (s *integrationSettings) Load() (bridge.Settings, error) { return s.value, nil }
func (s *integrationSettings) Save(v bridge.Settings) error   { s.value = v; return nil }

type bridgeManager struct {
	usecases agent.Usecases
	engine   *bridge.Service
	socket   *agentunix.Server
}

func (m bridgeManager) Configure(input agent.ConfigureInput) (agent.StateOutputData, error) {
	output, err := m.usecases.Configure.Execute(context.Background(), input)
	if err != nil {
		return agent.StateOutputData{}, err
	}
	return output.Data, nil
}

func (m bridgeManager) Get() bridge.State { return m.engine.Get() }

func (m bridgeManager) Close() {
	m.socket.Stop()
	m.engine.Close()
}

func TestDotnoteMCPBridgeIntegration(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	parent, child := "b0000000-0000-4000-8000-000000000001", "b0000000-0000-4000-8000-000000000002"
	noteID := "a0000000-0000-4000-8000-000000000001"
	lib := &integrationLibrary{value: domain.Library{
		Notebooks: []domain.Notebook{{ID: parent, Name: "Shared"}, {ID: child, Name: "Child", ParentID: &parent}},
		Notes:     []domain.Note{{ID: noteID, Title: "Welcome", Body: "hello", NotebookID: &parent, Status: "Active", UpdatedAt: 1}, {ID: "a0000000-0000-4000-8000-000000000002", Title: "Private child", Body: "secret", NotebookID: &child, Status: "Active", UpdatedAt: 1}},
	}}
	profile, err := os.MkdirTemp("", "dn")
	require.NoError(t, err)
	t.Cleanup(func() { _ = os.RemoveAll(profile) })
	svc := bridge.New(lib, &integrationSettings{}, "")
	socketServer := agentunix.New(profile)
	factory := appcontext.NewFactory(nil, &integrations.Integrations{AgentSocket: socketServer}, appcontext.Config{}, appcontext.WithAgent(svc))
	usecases := agent.NewUsecases(factory)
	socketServer.SetUsecases(usecases)
	mgr := bridgeManager{usecases: usecases, engine: svc, socket: socketServer}
	state, err := mgr.Configure(agent.ConfigureInput{Enabled: true, Books: []string{parent}, AllowProposals: false})
	require.NoError(t, err)
	require.True(t, state.Enabled)
	require.NoError(t, socketServer.Start())
	defer mgr.Close()
	workingDirectory, err := os.Getwd()
	require.NoError(t, err)
	mcpServer := mcpserver.New(socketServer.Path(), "")
	serverIn, clientToServer := io.Pipe()
	serverOut, serverToClient := io.Pipe()
	defer serverIn.Close()
	defer clientToServer.Close()
	defer serverOut.Close()
	defer serverToClient.Close()
	serverTransport := &mcp.IOTransport{Reader: serverIn, Writer: serverToClient}
	clientTransport := &mcp.IOTransport{Reader: serverOut, Writer: clientToServer}
	runErr := make(chan error, 1)
	go func() { runErr <- mcpServer.RunTransport(ctx, serverTransport) }()
	client := mcp.NewClient(&mcp.Implementation{Name: "Claude Code", Version: "1"}, nil)
	cs, err := client.Connect(ctx, clientTransport, nil)
	require.NoError(t, err)
	defer cs.Close()
	tools, err := cs.ListTools(ctx, nil)
	require.NoError(t, err)
	expected := []string{"list_notebooks", "search_notes", "read_note", "read_backlinks", "read_attachment", "list_templates", "propose_create_note", "propose_patch_note", "propose_set_note_status", "propose_set_task_checked", "propose_create_notebook", "sync_note", "propose_link_folder", "proposal_status"}
	require.Len(t, tools.Tools, len(expected))
	gotNames := make([]string, 0, len(tools.Tools))
	for _, tool := range tools.Tools {
		gotNames = append(gotNames, tool.Name)
	}
	require.Equal(t, expected, gotNames)
	require.Eventuallyf(t, func() bool {
		clients := svc.Get().Clients
		return len(clients) == 1 && clients[0].Name == "Claude Code" && clients[0].Project == filepath.Base(workingDirectory)
	}, time.Second, 10*time.Millisecond, "bridge clients: %+v; want client name Claude Code and project %q", svc.Get().Clients, filepath.Base(workingDirectory))
	call := func(name string, args map[string]any) *mcp.CallToolResult {
		t.Helper()
		r, e := cs.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: args})
		require.NoError(t, e)
		return r
	}
	decode := func(r *mcp.CallToolResult) map[string]any {
		t.Helper()
		require.NotEmpty(t, r.Content)
		txt, ok := r.Content[0].(*mcp.TextContent)
		require.True(t, ok)
		var out map[string]any
		require.NoError(t, json.Unmarshal([]byte(txt.Text), &out))
		return out
	}
	listed := decode(call("list_notebooks", map[string]any{}))
	books := listed["notebooks"].([]any)
	require.Len(t, books, 1)
	require.Equal(t, parent, books[0].(map[string]any)["id"])
	byURI := decode(call("read_note", map[string]any{"noteId": "dotnote:" + noteID}))
	require.Equal(t, "hello", byURI["body"])
	version := byURI["version"].(string)
	byLink := decode(call("read_note", map[string]any{"noteId": "[Welcome](dotnote:" + noteID + ")"}))
	require.Equal(t, noteID, byLink["id"])
	ro := call("propose_create_note", map[string]any{"notebookId": parent, "title": "New", "body": "body"})
	require.True(t, ro.IsError)
	_, err = mgr.Configure(agent.ConfigureInput{Enabled: true, Books: []string{parent}, AllowProposals: true})
	require.NoError(t, err)
	queued := call("propose_create_note", map[string]any{"notebookId": parent, "title": "New", "body": "body"})
	require.False(t, queued.IsError)
	require.Len(t, mgr.Get().Pending, 1)
	require.NoError(t, lib.Update(func(l *domain.Library) error { l.Notes[0].Body = "changed"; l.Notes[0].UpdatedAt = 2; return nil }))
	stale := call("propose_patch_note", map[string]any{"noteId": noteID, "version": version, "edits": []map[string]any{{"oldText": "hello", "newText": "bye"}}})
	require.True(t, stale.IsError)
	require.Contains(t, stale.Content[0].(*mcp.TextContent).Text, "stale")
	_, err = mgr.Configure(agent.ConfigureInput{Enabled: false})
	require.NoError(t, err)
	unavailable := call("list_notebooks", map[string]any{})
	require.True(t, unavailable.IsError)
	require.True(t, strings.Contains(unavailable.Content[0].(*mcp.TextContent).Text, "unavailable"))

	cs.Close()
	_, err = mgr.Configure(agent.ConfigureInput{Enabled: true, Books: []string{parent}, AllowProposals: true, DirectWrite: true})
	require.NoError(t, err)
	mcpServer2 := mcpserver.New(socketServer.Path(), "")
	serverIn2, clientToServer2 := io.Pipe()
	serverOut2, serverToClient2 := io.Pipe()
	defer serverIn2.Close()
	defer clientToServer2.Close()
	defer serverOut2.Close()
	defer serverToClient2.Close()
	go func() {
		runErr <- mcpServer2.RunTransport(ctx, &mcp.IOTransport{Reader: serverIn2, Writer: serverToClient2})
	}()
	client2 := mcp.NewClient(&mcp.Implementation{Name: "Direct agent", Version: "1"}, nil)
	cs2, err := client2.Connect(ctx, &mcp.IOTransport{Reader: serverOut2, Writer: clientToServer2}, nil)
	require.NoError(t, err)
	defer cs2.Close()
	tools2, err := cs2.ListTools(ctx, nil)
	require.NoError(t, err)
	require.Len(t, tools2.Tools, len(expected)+8)
	call2 := func(name string, args map[string]any) *mcp.CallToolResult {
		r, e := cs2.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: args})
		require.NoError(t, e)
		return r
	}
	decode2 := func(r *mcp.CallToolResult) map[string]any {
		require.NotEmpty(t, r.Content)
		var out map[string]any
		require.NoError(t, json.Unmarshal([]byte(r.Content[0].(*mcp.TextContent).Text), &out))
		return out
	}
	read2 := decode2(call2("read_note", map[string]any{"noteId": noteID}))
	updated := call2("update_note", map[string]any{"noteId": noteID, "version": read2["version"], "body": "direct"})
	require.False(t, updated.IsError)
	libNow, _ := lib.Load()
	require.Equal(t, "direct", libNow.Notes[0].Body)
	require.NotNil(t, libNow.Notes[0].AgentUnread)
	stale2 := call2("update_note", map[string]any{"noteId": noteID, "version": read2["version"], "body": "stale"})
	require.True(t, stale2.IsError)
	require.Contains(t, stale2.Content[0].(*mcp.TextContent).Text, "stale")
}
