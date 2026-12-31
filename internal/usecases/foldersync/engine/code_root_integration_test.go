package engine_test

import (
	"os"
	"path/filepath"
	"testing"

	"dotnote/internal/adapters/datasources/gitrepo"
	"dotnote/internal/adapters/integrations/codeeditor"
	"dotnote/internal/domain"
	"dotnote/internal/platform/fsutil/fsutiltest"

	"github.com/stretchr/testify/require"
)

func TestLinkedNotebookCodeRootDoesNotChangeVisibleBranch(t *testing.T) {
	syncer, _, folder, notebook := setup(t, gitrepo.Reader{})
	repo := filepath.Dir(folder)
	gitdir := filepath.Join(repo, ".git")
	require.NoError(t, os.Mkdir(gitdir, 0700))
	require.NoError(t, os.WriteFile(filepath.Join(gitdir, "HEAD"), []byte("ref: refs/heads/feature/integration\n"), 0600))
	require.NoError(t, os.Mkdir(filepath.Join(repo, "src"), 0700))
	require.NoError(t, os.WriteFile(filepath.Join(repo, "src", "main.go"), []byte("package main\n"), 0600))
	_, err := syncer.Enable(folder, notebook, nil)
	require.NoError(t, err)
	require.NoError(t, syncer.SyncNow())
	require.Equal(t, "feature/integration", syncer.Status()[0].Branch)
	root, err := codeeditor.CodeFolderRoot(folder, true, "")
	require.NoError(t, err)
	require.Equal(t, fsutiltest.Canonical(t, repo), root)
	file, err := codeeditor.ResolveCodeFile(root, domain.CodeLink{Path: "src/main.go", Line: 1})
	require.NoError(t, err)
	require.Equal(t, filepath.Join(root, "src", "main.go"), file)
	changes := 0
	syncer.SetStateListener(func() { changes++ })
	require.NoError(t, syncer.SyncNow())
	require.Equal(t, "feature/integration", syncer.Status()[0].Branch)
	require.Zero(t, changes)
}
