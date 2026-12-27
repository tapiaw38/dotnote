package mcpserver_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"io"
	"log"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"dotnote/internal/adapters/agentunix"
	attachmentstore "dotnote/internal/adapters/datasources/attachments"
	"dotnote/internal/adapters/integrations"
	"dotnote/internal/adapters/mcpserver"
	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	"dotnote/internal/usecases/agent"
	"dotnote/internal/usecases/agent/bridge"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type attachmentLog struct {
	mu   sync.Mutex
	data bytes.Buffer
}

func (l *attachmentLog) Write(data []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.data.Write(data)
}

func (l *attachmentLog) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.data.String()
}

func TestAttachmentToolsThroughMCPAndSocket(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	profile, err := os.MkdirTemp("", "dn-agent")
	require.NoError(t, err)
	t.Cleanup(func() { _ = os.RemoveAll(profile) })
	store := attachmentstore.New(profile)
	var imageBytes bytes.Buffer
	pixel := image.NewRGBA(image.Rect(0, 0, 1, 1))
	pixel.Set(0, 0, color.RGBA{R: 255, A: 255})
	require.NoError(t, png.Encode(&imageBytes, pixel))
	largeImage := append(bytes.Clone(imageBytes.Bytes()), make([]byte, (5<<20)-imageBytes.Len())...)
	imageID, imageName, err := store.Add("large.png", largeImage)
	require.NoError(t, err)
	textID, textName, err := store.Add("notes.txt", []byte("Café notes"))
	require.NoError(t, err)
	pdfID, pdfName, err := store.Add("file.pdf", []byte("not for disclosure"))
	require.NoError(t, err)
	privateID, privateName, err := store.Add("private.txt", []byte("hidden"))
	require.NoError(t, err)
	oversizedID, oversizedName, err := store.Add("oversized.png", append(bytes.Clone(largeImage), 0))
	require.NoError(t, err)
	reference := func(id, name string) string { return (domain.Attachment{ID: id, Name: name}).MarkdownReference() }
	shared, private := "shared", "private"
	lib := &integrationLibrary{value: domain.Library{
		Notebooks: []domain.Notebook{{ID: shared, Name: "Shared"}, {ID: private, Name: "Private"}},
		Notes: []domain.Note{
			{ID: "n", Title: "Note", Body: strings.Join([]string{reference(imageID, imageName), reference(textID, textName), reference(pdfID, pdfName), reference(oversizedID, oversizedName)}, "\n"), NotebookID: &shared, Status: "Active", UpdatedAt: 1},
			{ID: "secret", Title: "Secret", Body: reference(privateID, privateName), NotebookID: &private, Status: "Active", UpdatedAt: 1},
		},
	}}
	svc := bridge.New(lib, &integrationSettings{}, "")
	svc.SetAttachments(store)
	socket := agentunix.New(profile)
	factory := appcontext.NewFactory(nil, &integrations.Integrations{AgentSocket: socket}, appcontext.Config{}, appcontext.WithAgent(svc))
	operations := agent.NewUsecases(factory)
	socket.SetUsecases(operations)
	require.NoError(t, socket.Start())
	t.Cleanup(socket.Stop)
	_, err = svc.Configure(true, []string{shared}, true, nil, false)
	require.NoError(t, err)

	connect := func() *mcp.ClientSession {
		t.Helper()
		server := mcpserver.New(socket.Path(), "test")
		serverIn, clientOut := io.Pipe()
		clientIn, serverOut := io.Pipe()
		go func() { _ = server.RunTransport(ctx, &mcp.IOTransport{Reader: serverIn, Writer: serverOut}) }()
		client := mcp.NewClient(&mcp.Implementation{Name: "Test agent", Version: "1"}, nil)
		session, err := client.Connect(ctx, &mcp.IOTransport{Reader: clientIn, Writer: clientOut}, nil)
		require.NoError(t, err)
		t.Cleanup(func() {
			_ = session.Close()
			_ = serverIn.Close()
			_ = clientOut.Close()
			_ = clientIn.Close()
			_ = serverOut.Close()
			server.Close()
		})
		return session
	}
	call := func(session *mcp.ClientSession, name string, args map[string]any) *mcp.CallToolResult {
		t.Helper()
		result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: args})
		require.NoError(t, err)
		return result
	}
	toolNames := func(session *mcp.ClientSession) []string {
		t.Helper()
		list, err := session.ListTools(ctx, nil)
		require.NoError(t, err)
		var names []string
		for _, tool := range list.Tools {
			names = append(names, tool.Name)
		}
		return names
	}
	read := func(session *mcp.ClientSession, note, id string) *mcp.CallToolResult {
		return call(session, "read_attachment", map[string]any{"noteId": note, "attachmentId": id})
	}

	logs := &attachmentLog{}
	previous := log.Writer()
	log.SetOutput(logs)
	t.Cleanup(func() { log.SetOutput(previous) })
	readonly := connect()
	assert.Contains(t, toolNames(readonly), "read_attachment")
	assert.NotContains(t, toolNames(readonly), "add_attachment")
	result := read(readonly, "n", imageID)
	require.False(t, result.IsError)
	require.Len(t, result.Content, 2)
	imageContent, ok := result.Content[0].(*mcp.ImageContent)
	require.True(t, ok)
	assert.Equal(t, "image/png", imageContent.MIMEType)
	assert.Equal(t, largeImage, imageContent.Data)
	meta := result.Content[1].(*mcp.TextContent).Text
	assert.JSONEq(t, `{"name":"large.png","mimeType":"image/png","size":5242880}`, meta)
	text := read(readonly, "n", textID)
	require.False(t, text.IsError)
	assert.Equal(t, "Café notes", text.Content[0].(*mcp.TextContent).Text)
	pdf := read(readonly, "n", pdfID)
	require.False(t, pdf.IsError)
	require.Len(t, pdf.Content, 1)
	assert.JSONEq(t, `{"name":"file.pdf","mimeType":"application/pdf","size":18}`, pdf.Content[0].(*mcp.TextContent).Text)
	foreign := read(readonly, "n", privateID)
	missing := read(readonly, "n", strings.Repeat("0", 64)+".txt")
	require.True(t, foreign.IsError)
	require.True(t, missing.IsError)
	assert.Equal(t, missing.Content[0].(*mcp.TextContent).Text, foreign.Content[0].(*mcp.TextContent).Text)
	large := read(readonly, "n", oversizedID)
	require.True(t, large.IsError)
	assert.Contains(t, large.Content[0].(*mcp.TextContent).Text, "5 MB")
	assert.Len(t, large.Content, 1)
	assert.Equal(t, "read", svc.Get().Activity[0].Type)
	assert.NotContains(t, logs.String(), "Café notes")
	assert.NotContains(t, logs.String(), base64.StdEncoding.EncodeToString(imageBytes.Bytes()))
	assert.NoError(t, readonly.Close())

	_, err = svc.Configure(true, []string{shared}, true, nil, true)
	require.NoError(t, err)
	direct := connect()
	assert.Contains(t, toolNames(direct), "add_attachment")
	readNote := call(direct, "read_note", map[string]any{"noteId": "n"})
	require.False(t, readNote.IsError)
	var note map[string]any
	require.NoError(t, json.Unmarshal([]byte(readNote.Content[0].(*mcp.TextContent).Text), &note))
	upload := append(bytes.Clone(imageBytes.Bytes()), make([]byte, (350<<10)-imageBytes.Len())...)
	added := call(direct, "add_attachment", map[string]any{"noteId": "n", "version": note["version"], "name": "diagram.png", "data": base64.StdEncoding.EncodeToString(upload)})
	require.False(t, added.IsError, "%+v", added.Content)
	var addedData map[string]any
	require.NoError(t, json.Unmarshal([]byte(added.Content[0].(*mcp.TextContent).Text), &addedData))
	current, err := lib.Load()
	require.NoError(t, err)
	assert.Contains(t, current.Notes[0].Body, addedData["reference"])
	require.NotEmpty(t, current.Notes[0].Revisions)
	assert.NotContains(t, current.Notes[0].Revisions[0].Body, addedData["reference"])
	require.NotNil(t, current.Notes[0].AgentUnread)
	assert.True(t, *current.Notes[0].AgentUnread)
	stale := call(direct, "add_attachment", map[string]any{"noteId": "n", "version": note["version"], "name": "again.png", "data": base64.StdEncoding.EncodeToString(imageBytes.Bytes())})
	require.True(t, stale.IsError)
	assert.Contains(t, stale.Content[0].(*mcp.TextContent).Text, "stale")

	assert.NotContains(t, logs.String(), base64.StdEncoding.EncodeToString(upload))
	latest := call(direct, "read_note", map[string]any{"noteId": "n"})
	require.NoError(t, json.Unmarshal([]byte(latest.Content[0].(*mcp.TextContent).Text), &note))
	secret := "very-secret-attachment-data"
	bad := call(direct, "add_attachment", map[string]any{"noteId": "n", "version": note["version"], "name": "x.txt", "data": secret})
	require.True(t, bad.IsError)
	assert.NotContains(t, logs.String(), secret)
	assert.NotContains(t, logs.String(), base64.StdEncoding.EncodeToString([]byte(secret)))
}
