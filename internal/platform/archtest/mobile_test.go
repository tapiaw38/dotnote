package archtest

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMobileAndroidDependenciesStayPortable(t *testing.T) {
	root, err := filepath.Abs("../../..")
	require.NoError(t, err)
	command := exec.Command("go", "list", "-deps", "-f", "{{.ImportPath}} {{join .Imports \",\"}}", "./mobile")
	command.Dir = root
	command.Env = append(os.Environ(), "GOOS=android")
	output, err := command.CombinedOutput()
	require.NoError(t, err, string(output))
	for _, line := range strings.Split(string(output), "\n") {
		path, imports, _ := strings.Cut(line, " ")
		require.False(t, forbiddenMobileDep(path), path)
		if !strings.HasPrefix(path, "dotnote/") {
			continue
		}
		for _, imported := range strings.Split(imports, ",") {
			require.NotEqual(t, "os/exec", imported, path)
			require.False(t, forbiddenMobileDep(imported), path+" imports "+imported)
		}
	}
}

func forbiddenMobileDep(path string) bool {
	return path == "github.com/godbus/dbus/v5" || strings.HasPrefix(path, "github.com/godbus/dbus/") || path == "github.com/zalando/go-keyring" || strings.HasPrefix(path, "github.com/zalando/go-keyring/") || strings.HasPrefix(path, "github.com/wailsapp/")
}
