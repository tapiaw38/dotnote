package bootstrap

import (
	"path/filepath"
	"testing"

	"dotnote/internal/domain"
	"dotnote/internal/platform/config"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAgentNotebookSharesOnlyTheNewChildAndReportsLinkedAncestor(t *testing.T) {
	f := newLinkFixture(t)
	restore := true
	_, err := f.svc.Configure(true, []string{shared}, true, &restore, true)
	require.NoError(t, err)
	_, err = f.app.FolderSync.Enable(f.project, shared, nil)
	require.NoError(t, err)
	intermediate := "intermediate"
	parent := shared
	require.NoError(t, testLibrary(f.app).AddNotebook(domain.Notebook{ID: intermediate, Name: "Nested", ParentID: &parent}))
	_, err = f.svc.Configure(true, []string{shared, intermediate}, true, &restore, true)
	require.NoError(t, err)
	queued := f.call("propose_create_notebook", map[string]any{"parentNotebookId": intermediate, "name": "API"})
	id := queued["proposalId"].(string)
	proposal, err := f.svc.Review(id)
	require.NoError(t, err)
	assert.True(t, proposal.Linked)
	result, err := f.svc.Approve(id)
	require.NoError(t, err)
	assert.Equal(t, "approved", f.status(id))
	assert.ElementsMatch(t, []string{shared, intermediate, result.NotebookID}, f.svc.Get().Books)
	listed := f.call("list_notebooks", nil)
	assert.Contains(t, listed["linkedNotebookIds"], result.NotebookID)
	created := f.call("create_note", map[string]any{"notebookId": result.NotebookID, "title": "New", "body": "content"})
	read := f.call("read_note", map[string]any{"noteId": created["id"]})
	synced := f.call("sync_note", map[string]any{"noteId": created["id"], "version": read["version"]})
	assert.Equal(t, filepath.ToSlash(filepath.Join("Nested", "API", "New.md")), synced["relativePath"])
	reopened := New(config.Profile{Dir: f.profile})
	defer func() { _ = reopened.Close() }()
	state, err := reopened.Agents.RestoreSaved()
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{shared, intermediate, result.NotebookID}, state.Books)
}
