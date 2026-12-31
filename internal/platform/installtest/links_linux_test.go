package installtest

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func writeFile(t *testing.T, path, value string, mode os.FileMode) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
	require.NoError(t, os.WriteFile(path, []byte(value), mode))
}

func TestInstallerUpgradesLaunchersAndHandlesURIInIsolation(t *testing.T) {
	for _, scenario := range []struct {
		name     string
		fallback bool
		home     string
	}{
		{name: "old primary", home: "home"},
		{name: "old fallback", fallback: true, home: "home"},
		{name: "spaces", home: "home with spaces"},
		{name: "reserved characters", home: "home \"$x\" `y` \\z 100%u"},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			fallback := scenario.fallback
			root := t.TempDir()
			home := filepath.Join(root, scenario.home)
			data := filepath.Join(root, "data with spaces")
			checkout := filepath.Join(root, "checkout")
			stubs := filepath.Join(root, "stubs")
			capture, database := filepath.Join(root, "capture"), filepath.Join(root, "database")
			script, err := os.ReadFile("../../../install.sh")
			require.NoError(t, err)
			writeFile(t, filepath.Join(checkout, "install.sh"), string(script), 0o700)
			writeFile(t, filepath.Join(checkout, "wails.json"), "{}", 0o600)
			writeFile(t, filepath.Join(checkout, "build", "appicon.png"), "icon", 0o600)
			fake := filepath.Join(root, "fake-dotnote")
			writeFile(t, fake, "#!/bin/sh\nprintf '%s\\n' \"$@\" > \"$CAPTURE\"\n", 0o700)
			writeFile(t, filepath.Join(stubs, "wails"), "#!/bin/sh\nmkdir -p build/bin\ncp \"$FAKE_BINARY\" build/bin/dotnote\nchmod +x build/bin/dotnote\n", 0o700)
			writeFile(t, filepath.Join(stubs, "pkg-config"), "#!/bin/sh\nexit 0\n", 0o700)
			writeFile(t, filepath.Join(stubs, "update-desktop-database"), "#!/bin/sh\nprintf '%s' \"$1\" > \"$DATABASE_MARK\"\n", 0o700)
			apps := filepath.Join(data, "applications")
			primary := filepath.Join(apps, "dotnote.desktop")
			launcher := primary
			legacy := "[Desktop Entry]\nType=Application\nName=Dotnote\nExec=" + filepath.Join(home, ".local", "bin", "dotnote") + "\n"
			if fallback {
				writeFile(t, primary, "[Desktop Entry]\nExec=/other/application\n", 0o600)
				launcher = filepath.Join(apps, "dotnote-wails.desktop")
			}
			writeFile(t, launcher, legacy, 0o600)
			env := []string{"PATH=" + stubs + string(os.PathListSeparator) + os.Getenv("PATH"), "HOME=" + home, "XDG_DATA_HOME=" + data, "FAKE_BINARY=" + fake, "CAPTURE=" + capture, "DATABASE_MARK=" + database}
			cmd := exec.Command(filepath.Join(checkout, "install.sh"))
			cmd.Env = env
			output, err := cmd.CombinedOutput()
			require.NoError(t, err, string(output))
			installed, err := os.ReadFile(launcher)
			require.NoError(t, err)
			require.Contains(t, string(installed), "MimeType=x-scheme-handler/dotnote;")
			marked, err := os.ReadFile(database)
			require.NoError(t, err)
			require.Equal(t, apps, string(marked))
			if fallback {
				unchanged, err := os.ReadFile(primary)
				require.NoError(t, err)
				require.Contains(t, string(unchanged), "/other/application")
			} else {
				require.NoFileExists(t, filepath.Join(apps, "dotnote-wails.desktop"))
			}
			if validator, err := exec.LookPath("desktop-file-validate"); err == nil {
				output, err := exec.Command(validator, launcher).CombinedOutput()
				require.NoError(t, err, string(output))
			}
			cmd = exec.Command(filepath.Join(checkout, "install.sh"))
			cmd.Env = env
			output, err = cmd.CombinedOutput()
			require.NoError(t, err, string(output))
			reinstalled, err := os.ReadFile(launcher)
			require.NoError(t, err)
			require.Equal(t, string(installed), string(reinstalled))
			link := "dotnote:01234567-89ab-cdef-0123-456789abcdef"
			arguments := launcherCommand(t, string(reinstalled), link)
			require.Equal(t, []string{filepath.Join(home, ".local", "bin", "dotnote"), link}, arguments)
			cmd = exec.Command(arguments[0], arguments[1:]...)
			cmd.Env = env
			output, err = cmd.CombinedOutput()
			require.NoError(t, err, string(output))
			forwarded, err := os.ReadFile(capture)
			require.NoError(t, err)
			require.Equal(t, link+"\n", string(forwarded))
		})
	}
}
