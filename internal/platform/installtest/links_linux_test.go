package installtest

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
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
		spaces   bool
	}{{"old primary", false, false}, {"old fallback", true, false}, {"spaces", false, true}} {
		t.Run(scenario.name, func(t *testing.T) {
			fallback := scenario.fallback
			root := t.TempDir()
			home := filepath.Join(root, "home")
			if scenario.spaces {
				home = filepath.Join(root, "home with spaces")
			}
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
			writeFile(t, fake, "#!/bin/sh\nprintf '%s' \"$@\" > \"$CAPTURE\"\n", 0o700)
			writeFile(t, filepath.Join(stubs, "wails"), "#!/bin/sh\nmkdir -p build/bin\ncp \"$FAKE_BINARY\" build/bin/dotnote\nchmod +x build/bin/dotnote\n", 0o700)
			writeFile(t, filepath.Join(stubs, "pkg-config"), "#!/bin/sh\nexit 0\n", 0o700)
			writeFile(t, filepath.Join(stubs, "update-desktop-database"), "#!/bin/sh\nprintf '%s' \"$1\" > \"$DATABASE_MARK\"\n", 0o700)
			writeFile(t, filepath.Join(stubs, "xdg-mime"), "#!/bin/sh\n[ \"$1\" = query ] || exit 2\nprintf '%s\\n' \"$DESKTOP_NAME\"\n", 0o700)
			apps := filepath.Join(data, "applications")
			primary := filepath.Join(apps, "dotnote.desktop")
			launcher := primary
			legacy := "[Desktop Entry]\nType=Application\nName=Dotnote\nExec=" + filepath.Join(home, ".local", "bin", "dotnote") + "\n"
			if fallback {
				writeFile(t, primary, "[Desktop Entry]\nExec=/other/application\n", 0o600)
				launcher = filepath.Join(apps, "dotnote-wails.desktop")
			}
			writeFile(t, launcher, legacy, 0o600)
			env := []string{"PATH=" + stubs + string(os.PathListSeparator) + os.Getenv("PATH"), "HOME=" + home, "XDG_DATA_HOME=" + data, "XDG_CONFIG_HOME=" + filepath.Join(root, "config"), "XDG_DATA_DIRS=" + filepath.Join(root, "empty"), "XDG_CURRENT_DESKTOP=generic", "DESKTOP_SESSION=generic", "DISPLAY=:987654", "BROWSER=/bin/false", "FAKE_BINARY=" + fake, "CAPTURE=" + capture, "DATABASE_MARK=" + database, "DESKTOP_NAME=" + filepath.Base(launcher)}
			cmd := exec.Command(filepath.Join(checkout, "install.sh"))
			cmd.Env = env
			output, err := cmd.CombinedOutput()
			require.NoError(t, err, string(output))
			installed, err := os.ReadFile(launcher)
			require.NoError(t, err)
			require.Contains(t, string(installed), "MimeType=x-scheme-handler/dotnote;")
			expectedExec := filepath.Join(home, ".local", "bin", "dotnote")
			if scenario.spaces {
				expectedExec = strings.ReplaceAll(expectedExec, " ", `\ `)
			}
			require.Contains(t, string(installed), "Exec="+expectedExec+" %u")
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
			opener, err := exec.LookPath("xdg-open")
			require.NoError(t, err)
			link := "dotnote:01234567-89ab-cdef-0123-456789abcdef"
			cmd = exec.Command(opener, link)
			cmd.Env = env
			output, err = cmd.CombinedOutput()
			require.NoError(t, err, string(output))
			forwarded, err := os.ReadFile(capture)
			require.NoError(t, err)
			require.Equal(t, link, strings.TrimSpace(string(forwarded)))
		})
	}
}
