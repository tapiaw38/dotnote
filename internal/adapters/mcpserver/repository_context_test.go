package mcpserver

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRepositoryContextUsesCurrentFolderWithoutReturningItsPath(t *testing.T) {
	root := t.TempDir()
	repository := filepath.Join(root, "api-pagos")
	require.NoError(t, os.Mkdir(repository, 0700))
	command := exec.Command("git", "init", "-q", "-b", "feature/context")
	command.Dir = repository
	command.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + root, "GIT_CONFIG_GLOBAL=" + os.DevNull, "GIT_CONFIG_SYSTEM=" + os.DevNull}
	output, err := command.CombinedOutput()
	require.NoError(t, err, string(output))
	previous, err := os.Getwd()
	require.NoError(t, err)
	require.NoError(t, os.Chdir(repository))
	t.Cleanup(func() { require.NoError(t, os.Chdir(previous)) })

	context := New("unused", "").repositoryContext()
	require.Equal(t, "api-pagos", context["project"])
	require.Equal(t, "feature/context", context["branch"])
	require.Empty(t, context["commit"])
	require.NotContains(t, context, "path")

	outside := filepath.Join(root, "outside-project")
	require.NoError(t, os.Mkdir(outside, 0700))
	require.NoError(t, os.Chdir(outside))
	context = New("unused", "").repositoryContext()
	require.Equal(t, "outside-project", context["project"])
	require.Empty(t, context["branch"])
	require.Empty(t, context["commit"])
}
