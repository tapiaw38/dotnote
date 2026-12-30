package engine_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"dotnote/internal/adapters/datasources/gitrepo"
	"dotnote/internal/adapters/datasources/markdownio"

	"github.com/stretchr/testify/require"
)

func TestLinkedBranchUsesOriginReaderAndStaysOutOfNotesAndMarkdown(t *testing.T) {
	s, library, folder, notebook := setup(t, gitrepo.Reader{})
	gitdir := filepath.Join(folder, ".git")
	require.NoError(t, os.Mkdir(gitdir, 0700))
	require.NoError(t, os.WriteFile(filepath.Join(gitdir, "HEAD"), []byte("ref: refs/heads/feature/private-linked-marker\n"), 0600))
	require.NoError(t, os.WriteFile(filepath.Join(folder, "Note.md"), []byte("ordinary body\n"), 0600))
	_, err := s.Enable(folder, notebook, nil)
	require.NoError(t, err)
	require.NoError(t, s.SyncNow())
	info, found := gitrepo.Read(folder)
	require.True(t, found)
	require.Equal(t, "feature/private-linked-marker", info.Branch)
	require.Equal(t, info.Branch, s.Status()[0].Branch)
	data, err := library.LoadLibrary()
	require.NoError(t, err)
	require.Len(t, data.Notes, 1)
	encoded, err := json.Marshal(data.Notes[0])
	require.NoError(t, err)
	require.NotContains(t, string(encoded), "private-linked-marker")
	output := filepath.Join(t.TempDir(), "export.md")
	_, err = markdownio.NewExporter(nil).ExportSingle(output, data.Notes[0])
	require.NoError(t, err)
	exported, err := os.ReadFile(output)
	require.NoError(t, err)
	require.Contains(t, string(exported), "ordinary body")
	require.NotContains(t, string(exported), "private-linked-marker")
	synced, err := os.ReadFile(filepath.Join(folder, "Note.md"))
	require.NoError(t, err)
	require.NotContains(t, string(synced), "private-linked-marker")
}
