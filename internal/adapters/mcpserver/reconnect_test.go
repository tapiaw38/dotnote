package mcpserver

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"net"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type bridgeRequest struct {
	ID   int64  `json:"id"`
	Tool string `json:"tool"`
}

type fakeBridge struct {
	t      *testing.T
	path   string
	answer func(net.Conn, bridgeRequest)
	mu     sync.Mutex
	tools  []string
	conns  []net.Conn
	socket net.Listener
}

func reply(conn net.Conn, id any, result any) {
	_ = json.NewEncoder(conn).Encode(map[string]any{"id": id, "result": result})
}

func newFakeBridge(t *testing.T) *fakeBridge {
	t.Helper()
	dir, err := os.MkdirTemp("", "dn")
	require.NoError(t, err)
	b := &fakeBridge{t: t, path: filepath.Join(dir, "s")}
	b.start()
	t.Cleanup(func() {
		b.stop()
		_ = os.RemoveAll(dir)
	})
	return b
}

func (b *fakeBridge) start() {
	b.t.Helper()
	socket, err := net.Listen("unix", b.path)
	require.NoError(b.t, err)
	b.socket = socket
	go func() {
		for {
			conn, err := socket.Accept()
			if err != nil {
				return
			}
			b.mu.Lock()
			b.conns = append(b.conns, conn)
			b.mu.Unlock()
			go b.serve(conn)
		}
	}()
}

func (b *fakeBridge) serve(conn net.Conn) {
	lines := bufio.NewScanner(conn)
	for lines.Scan() {
		var request bridgeRequest
		if json.Unmarshal(lines.Bytes(), &request) != nil {
			return
		}
		b.mu.Lock()
		b.tools = append(b.tools, request.Tool)
		answer := b.answer
		b.mu.Unlock()
		if request.Tool != "hello" && answer != nil {
			answer(conn, request)
			continue
		}
		reply(conn, request.ID, request.Tool)
	}
}

func (b *fakeBridge) stop() {
	_ = b.socket.Close()
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, conn := range b.conns {
		_ = conn.Close()
	}
	b.conns = nil
}

func (b *fakeBridge) respond(answer func(net.Conn, bridgeRequest)) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.answer, b.tools = answer, nil
}

func (b *fakeBridge) received() []string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return append([]string{}, b.tools...)
}

func connectAgent(t *testing.T, server *Server) func(string) (string, bool) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	serverIn, toServer := io.Pipe()
	serverOut, toClient := io.Pipe()
	go func() { _ = server.RunTransport(ctx, &mcp.IOTransport{Reader: serverIn, Writer: toClient}) }()
	session, err := mcp.NewClient(&mcp.Implementation{Name: "agent", Version: "1"}, nil).Connect(ctx, &mcp.IOTransport{Reader: serverOut, Writer: toServer}, nil)
	require.NoError(t, err)
	t.Cleanup(func() {
		cancel()
		_ = toServer.Close()
		_ = toClient.Close()
	})
	arguments := map[string]map[string]any{
		"create_note": {"notebookId": "b", "title": "New", "body": "x"},
	}
	return func(tool string) (string, bool) {
		t.Helper()
		result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: tool, Arguments: arguments[tool]})
		require.NoError(t, err)
		return result.Content[0].(*mcp.TextContent).Text, result.IsError
	}
}

func TestAgentReconnectsAfterDotnoteRestarts(t *testing.T) {
	bridge := newFakeBridge(t)
	call := connectAgent(t, New(bridge.path, "p"))
	_, failed := call("list_notebooks")
	require.False(t, failed)

	bridge.stop()
	text, failed := call("list_notebooks")
	require.True(t, failed)
	assert.Contains(t, text, "unavailable")

	bridge.respond(nil)
	bridge.start()
	text, failed = call("create_note")
	require.False(t, failed, text)
	assert.Equal(t, []string{"hello", "create_note"}, bridge.received())
}

func TestAgentRecoversFromABrokenExchange(t *testing.T) {
	late := func(conn net.Conn, request bridgeRequest) {
		time.Sleep(300 * time.Millisecond)
		reply(conn, request.ID, "late")
	}
	tests := map[string]struct {
		tool   string
		answer func(net.Conn, bridgeRequest)
		want   string
	}{
		"when a read times out":            {tool: "list_notebooks", answer: late, want: "did not respond"},
		"when a write times out":           {tool: "create_note", answer: late, want: "may or may not have been applied"},
		"when the bridge closes a write":   {tool: "create_note", answer: func(conn net.Conn, _ bridgeRequest) { _ = conn.Close() }, want: "may or may not have been applied"},
		"when the bridge closes a read":    {tool: "list_notebooks", answer: func(conn net.Conn, _ bridgeRequest) { _ = conn.Close() }, want: "unavailable"},
		"when a read gets another id":      {tool: "list_notebooks", answer: func(conn net.Conn, _ bridgeRequest) { reply(conn, 99, "other") }, want: "invalid response"},
		"when a write gets another id":     {tool: "create_note", answer: func(conn net.Conn, _ bridgeRequest) { reply(conn, 99, "other") }, want: "may or may not have been applied"},
		"when a result comes without id":   {tool: "list_notebooks", answer: func(conn net.Conn, _ bridgeRequest) { reply(conn, nil, "other") }, want: "invalid response"},
		"when the answer cannot be parsed": {tool: "list_notebooks", answer: func(conn net.Conn, _ bridgeRequest) { _, _ = conn.Write([]byte("nonsense\n")) }, want: "invalid response"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			bridge := newFakeBridge(t)
			server := New(bridge.path, "p")
			server.bridge.timeout = 100 * time.Millisecond
			call := connectAgent(t, server)
			_, failed := call("list_notebooks")
			require.False(t, failed)

			bridge.respond(tc.answer)
			text, failed := call(tc.tool)
			require.True(t, failed)
			assert.Contains(t, text, tc.want)
			assert.Equal(t, []string{tc.tool}, bridge.received(), "a request is never sent twice")

			time.Sleep(250 * time.Millisecond)
			bridge.respond(nil)
			for range 2 {
				text, failed = call("list_notebooks")
				require.False(t, failed, text)
				assert.Equal(t, `"list_notebooks"`, text)
			}
			assert.Equal(t, []string{"hello", "list_notebooks", "list_notebooks"}, bridge.received())
		})
	}
}

func TestAgentKeepsTheConnectionAfterAnErrorWithoutID(t *testing.T) {
	bridge := newFakeBridge(t)
	call := connectAgent(t, New(bridge.path, "p"))
	_, failed := call("list_notebooks")
	require.False(t, failed)
	bridge.respond(func(conn net.Conn, _ bridgeRequest) {
		_ = json.NewEncoder(conn).Encode(map[string]any{"id": nil, "error": "Invalid request."})
	})

	text, failed := call("create_note")
	require.True(t, failed)
	assert.Equal(t, "Invalid request.", text)

	bridge.respond(nil)
	_, failed = call("list_notebooks")
	require.False(t, failed)
	assert.Equal(t, []string{"list_notebooks"}, bridge.received())
}
