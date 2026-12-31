package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"dotnote/internal/adapters/integrations/commandclient"
	"dotnote/internal/usecases/library"
	"github.com/stretchr/testify/require"
)

type rowsBackend struct {
	Backend
	query string
}

func encodeTestResponse(value any) commandclient.Response {
	data, _ := json.Marshal(value)
	return commandclient.Response{Data: data}
}

func (b *rowsBackend) Search(_ context.Context, query string) (commandclient.Response, error) {
	b.query = query
	book := "book"
	return encodeTestResponse(library.SearchNotesOutput{Data: []library.NoteOutputData{{ID: "abcdefgh123", Title: "Title\nforged\trow\u009b", Status: "Active\nfalse", NotebookID: &book}}}), nil
}

func (b *rowsBackend) Notebooks(context.Context) (commandclient.Response, error) {
	return encodeTestResponse(library.ListNotebooksOutput{Data: []library.NotebookOutputData{{ID: "book", Name: "Book\nforged\tcolumn"}}}), nil
}

func (b *rowsBackend) Resolve(context.Context, string) (commandclient.Response, error) {
	return encodeTestResponse(library.ResolveNoteOutput{Data: library.ResolveNoteOutputData{Candidates: []library.NoteCandidateOutputData{{ID: "abcdefgh", Title: "Title\nforged\trow"}}}}), nil
}

type promptBackend struct{ Backend }

func (promptBackend) Resolve(context.Context, string) (commandclient.Response, error) {
	return encodeTestResponse(library.ResolveNoteOutput{Data: library.ResolveNoteOutputData{ID: "note"}}), nil
}

func (promptBackend) Append(_ context.Context, _, body string) (commandclient.Response, error) {
	if body != "hello" {
		panic("unexpected input")
	}
	return encodeTestResponse(struct{}{}), nil
}

func TestAppendPromptsForTerminalInput(t *testing.T) {
	inputPath := filepath.Join(t.TempDir(), "input")
	require.NoError(t, os.WriteFile(inputPath, []byte("hello"), 0o600))
	input, err := os.Open(inputPath)
	require.NoError(t, err)
	defer input.Close()
	var out, stderr bytes.Buffer
	r := runner{backend: promptBackend{}, stdin: input, stdinTerminal: true, out: &out, errOut: &stderr}
	require.NoError(t, r.append(context.Background(), arguments{values: []string{"note"}}))
	require.Contains(t, stderr.String(), "Ctrl+D")
}

func TestRowsStaySingleLineAndJSONRemainsExact(t *testing.T) {
	backend := &rowsBackend{}
	var output bytes.Buffer
	r := runner{backend: backend, out: &output}
	require.NoError(t, r.list(context.Background(), arguments{values: []string{"tag:a", "status:b"}}))
	require.Equal(t, "tag:a status:b", backend.query)
	require.Equal(t, 1, strings.Count(output.String(), "\n"))
	require.Contains(t, output.String(), "Title forged row")
	require.Contains(t, output.String(), "Book forged column")
	require.Contains(t, output.String(), "Active false")
	output.Reset()
	require.NoError(t, r.list(context.Background(), arguments{json: true}))
	var result struct {
		Notes []library.NoteOutputData `json:"notes"`
	}
	require.NoError(t, json.Unmarshal(output.Bytes(), &result))
	require.Equal(t, "Title\nforged\trow\u009b", result.Notes[0].Title)
	output.Reset()
	r.terminal = true
	require.NoError(t, r.list(context.Background(), arguments{json: true}))
	require.NotContains(t, output.String(), "\u009b")
	require.NoError(t, json.Unmarshal(output.Bytes(), &result))
	require.Equal(t, "Title\nforged\trow\u009b", result.Notes[0].Title)
	require.Equal(t, "Active\nfalse", result.Notes[0].Status)
	_, err := r.resolve(context.Background(), "Title")
	require.Error(t, err)
	require.Equal(t, 1, strings.Count(err.Error(), "\n"))
	require.Contains(t, err.Error(), "Title forged row")
}
