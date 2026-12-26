package bootstrap

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"dotnote/internal/domain"
	"dotnote/internal/platform/config"
	"dotnote/internal/usecases/agent"
	"dotnote/internal/usecases/library"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type acceptFixture struct {
	t       *testing.T
	app     *Context
	folder  string
	session string
	noteID  string
}

func newAcceptFixture(t *testing.T) *acceptFixture {
	t.Helper()
	f := &acceptFixture{t: t, app: New(config.Profile{Dir: t.TempDir()}), folder: t.TempDir(), noteID: "a0000000-0000-4000-8000-000000000021"}
	t.Cleanup(func() { _ = f.app.Close() })
	book := "book"
	require.NoError(t, testLibrary(f.app).AddNotebook(domain.Notebook{ID: book, Name: "Book"}))
	require.NoError(t, testLibrary(f.app).CreateNote(domain.Note{ID: f.noteID, NotebookID: &book, Title: "Plan", Body: "one\ntwo\n", Tags: []string{}, Status: "Active"}))
	_, err := f.app.FolderSync.Enable(f.folder, book, nil)
	require.NoError(t, err)
	_, err = f.app.Agents.Configure(true, []string{book}, true, nil)
	require.NoError(t, err)
	f.session = f.app.Agents.NewSession()
	f.call("hello", map[string]any{"name": "agent"})
	return f
}

func (f *acceptFixture) call(tool string, input map[string]any) map[string]any {
	f.t.Helper()
	out, err := f.app.Agents.Dispatch(f.session, tool, input)
	require.NoError(f.t, err)
	return out.(map[string]any)
}

func (f *acceptFixture) propose(tool string, input map[string]any) string {
	f.t.Helper()
	input["noteId"] = f.noteID
	input["version"] = f.call("read_note", map[string]any{"noteId": f.noteID})["version"]
	return f.call(tool, input)["proposalId"].(string)
}

func (f *acceptFixture) patch() string {
	return f.propose("propose_patch_note", map[string]any{"edits": []any{map[string]any{"oldText": "two", "newText": "three"}}})
}

func (f *acceptFixture) note(id string) library.NoteOutputData {
	f.t.Helper()
	output, err := f.app.Usecases.Library.GetNote.Execute(context.Background(), library.GetNoteInput{NoteID: id})
	require.Nil(f.t, err)
	return output.Data
}

func (f *acceptFixture) status(id string) any {
	return f.call("proposal_status", map[string]any{"proposalId": id})["status"]
}

func TestAcceptAppliesAProposalAndClosesIt(t *testing.T) {
	tests := map[string]struct {
		propose func(*acceptFixture) string
		check   func(*testing.T, library.NoteOutputData)
		file    string
		text    string
	}{
		"when it edits the text": {
			propose: (*acceptFixture).patch,
			check: func(t *testing.T, note library.NoteOutputData) {
				assert.Equal(t, "one\nthree\n", note.Body)
				require.NotEmpty(t, note.Revisions)
				assert.Equal(t, "one\ntwo\n", note.Revisions[0].Body)
			},
			file: "Plan.md", text: "one\nthree\n",
		},
		"when it changes the status": {
			propose: func(f *acceptFixture) string {
				return f.propose("propose_set_note_status", map[string]any{"status": "Completed"})
			},
			check: func(t *testing.T, note library.NoteOutputData) { assert.Equal(t, "Completed", note.Status) },
			file:  "Plan.md", text: "one\ntwo\n",
		},
		"when it creates a note": {
			propose: func(f *acceptFixture) string {
				return f.call("propose_create_note", map[string]any{"notebookId": "book", "title": "New", "body": "new\n"})["proposalId"].(string)
			},
			check: func(t *testing.T, note library.NoteOutputData) { assert.Equal(t, "New", note.Title) },
			file:  "New.md", text: "new\n",
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			f := newAcceptFixture(t)
			id := tc.propose(f)

			output, err := f.app.Usecases.Agent.Accept.Execute(context.Background(), agent.AcceptInput{ProposalID: id})

			require.Nil(t, err)
			saved := f.note(output.Data.ID)
			assert.Equal(t, saved, output.Data)
			require.NotNil(t, saved.AgentUnread)
			assert.True(t, *saved.AgentUnread)
			tc.check(t, saved)
			assert.Equal(t, "approved", f.status(id))
			assert.Empty(t, f.app.Agents.Get().Pending)
			_, again := f.app.Agents.Accept(id)
			require.Error(t, again)

			require.NoError(t, f.app.FolderSync.SyncNow())
			written, readErr := os.ReadFile(filepath.Join(f.folder, tc.file))
			require.NoError(t, readErr)
			assert.Equal(t, tc.text, string(written))
		})
	}
}

func TestAcceptKeepsTheNoteAndTheProposalOnConflict(t *testing.T) {
	f := newAcceptFixture(t)
	id := f.patch()
	require.NoError(t, testLibrary(f.app).UpdateNoteBody(f.noteID, "written elsewhere"))

	_, err := f.app.Agents.Accept(id)

	require.ErrorContains(t, err, "The note changed since the agent read it")
	assert.Equal(t, "written elsewhere", f.note(f.noteID).Body)
	assert.Equal(t, "pending", f.status(id))
	require.NoError(t, f.app.Agents.Reject(id))
	assert.Equal(t, "rejected", f.status(id))
}

func TestAcceptNeverOverwritesAConcurrentEdit(t *testing.T) {
	for range 20 {
		f := newAcceptFixture(t)
		id := f.patch()
		edited := make(chan error, 1)
		go func() { edited <- testLibrary(f.app).UpdateNoteBody(f.noteID, "written elsewhere") }()

		_, _ = f.app.Agents.Accept(id)

		require.NoError(t, <-edited)
		assert.Equal(t, "written elsewhere", f.note(f.noteID).Body)
	}
}
