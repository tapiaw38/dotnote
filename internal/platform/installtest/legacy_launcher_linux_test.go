package installtest

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const releasedLauncher = `[Desktop Entry]
Type=Application
Name=NAME
Comment=Markdown notes
Exec=HOME/.local/bin/dotnote
Icon=HOME/.local/share/icons/hicolor/512x512/apps/FILE.png
Terminal=false
Categories=Utility;TextEditor;
StartupWMClass=dotnote
`

func runInstaller(t *testing.T, root, home, data string) string {
	t.Helper()
	checkout, stubs := filepath.Join(root, "checkout"), filepath.Join(root, "stubs")
	script, err := os.ReadFile("../../../install.sh")
	require.NoError(t, err)
	writeFile(t, filepath.Join(checkout, "install.sh"), string(script), 0o700)
	writeFile(t, filepath.Join(checkout, "wails.json"), "{}", 0o600)
	writeFile(t, filepath.Join(checkout, "build", "appicon.png"), "icon", 0o600)
	writeFile(t, filepath.Join(stubs, "wails"), "#!/bin/sh\nmkdir -p build/bin\nprintf x > build/bin/dotnote\nchmod +x build/bin/dotnote\n", 0o700)
	writeFile(t, filepath.Join(stubs, "pkg-config"), "#!/bin/sh\nexit 0\n", 0o700)
	writeFile(t, filepath.Join(stubs, "update-desktop-database"), "#!/bin/sh\nexit 0\n", 0o700)
	command := exec.Command(filepath.Join(checkout, "install.sh"))
	command.Env = []string{"PATH=" + stubs + string(os.PathListSeparator) + os.Getenv("PATH"), "HOME=" + home}
	if data != "" {
		command.Env = append(command.Env, "XDG_DATA_HOME="+data)
	}
	output, err := command.CombinedOutput()
	require.NoError(t, err, string(output))
	return string(output)
}

func launcherFor(home, file, name string) string {
	return strings.NewReplacer("HOME", home, "NAME", name, "FILE", file).Replace(releasedLauncher)
}

func TestInstallerRetiresOnlyItsOwnDefaultLauncher(t *testing.T) {
	cases := map[string]struct {
		file    string
		content func(home string) string
		removed bool
		output  string
	}{
		"released launcher": {
			file:    "dotnote",
			content: func(home string) string { return launcherFor(home, "dotnote", "Dotnote") },
			removed: true,
			output:  "Removed the previous launcher",
		},
		"released fallback launcher": {
			file:    "dotnote-wails",
			content: func(home string) string { return launcherFor(home, "dotnote-wails", "Dotnote (Wails)") },
			removed: true,
			output:  "Removed the previous launcher",
		},
		"launcher edited by the user": {
			file: "dotnote",
			content: func(home string) string {
				return launcherFor(home, "dotnote", "Dotnote") + "Keywords=mine;\n"
			},
			output: "Kept a modified Dotnote launcher",
		},
		"launcher with other arguments": {
			file: "dotnote",
			content: func(home string) string {
				return strings.Replace(launcherFor(home, "dotnote", "Dotnote"), "bin/dotnote\n", "bin/dotnote --user-data-dir /work\n", 1)
			},
		},
		"another application": {
			file:    "dotnote",
			content: func(string) string { return launcherFor("/opt/other", "dotnote", "Dotnote") },
		},
	}
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			home, data := filepath.Join(root, "home"), filepath.Join(root, "data")
			old := filepath.Join(home, ".local", "share", "applications", test.file+".desktop")
			icon := filepath.Join(home, ".local", "share", "icons", "hicolor", "512x512", "apps", test.file+".png")
			content := test.content(home)
			writeFile(t, old, content, 0o600)
			writeFile(t, icon, "icon", 0o600)

			output := runInstaller(t, root, home, data)

			require.FileExists(t, filepath.Join(data, "applications", "dotnote.desktop"))
			require.FileExists(t, icon)
			if test.removed {
				require.NoFileExists(t, old)
			} else {
				kept, err := os.ReadFile(old)
				require.NoError(t, err)
				require.Equal(t, content, string(kept))
				require.NotContains(t, output, "Removed the previous launcher")
			}
			require.Contains(t, output, test.output)
		})
	}
}

func TestInstallerRetiresItsCurrentLauncherWhenTheDataFolderMoves(t *testing.T) {
	root := t.TempDir()
	home, data := filepath.Join(root, "home with spaces"), filepath.Join(root, "data")
	old := filepath.Join(home, ".local", "share", "applications", "dotnote.desktop")
	runInstaller(t, root, home, "")
	require.FileExists(t, old)

	runInstaller(t, root, home, data)

	require.NoFileExists(t, old)
	require.FileExists(t, filepath.Join(data, "applications", "dotnote.desktop"))
}

func TestInstallerKeepsItsLauncherWhenBothFoldersAreTheSame(t *testing.T) {
	root := t.TempDir()
	home, data := filepath.Join(root, "home"), filepath.Join(root, "data")
	require.NoError(t, os.MkdirAll(filepath.Join(home, ".local", "share"), 0o700))
	require.NoError(t, os.Symlink(filepath.Join(home, ".local", "share"), data))
	launcher := filepath.Join(home, ".local", "share", "applications", "dotnote.desktop")

	runInstaller(t, root, home, data)
	runInstaller(t, root, home, home+"/.local/share/")
	runInstaller(t, root, home, "")

	require.FileExists(t, launcher)
}
