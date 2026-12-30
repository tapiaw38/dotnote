package codeeditor

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestResolveWindowsProgramUsesNativeSiblingForCodeLaunchers(t *testing.T) {
	root := t.TempDir()
	launcher := filepath.Join(root, "Microsoft VS Code", "bin", "code.cmd")
	want := filepath.Join(root, "Microsoft VS Code", "Code.exe")
	require.NoError(t, os.MkdirAll(filepath.Dir(launcher), 0700))
	require.NoError(t, os.WriteFile(launcher, nil, 0600))
	require.NoError(t, os.WriteFile(want, nil, 0600))
	manifest := filepath.Join(root, "Microsoft VS Code", "resources", "app", "package.json")
	require.NoError(t, os.MkdirAll(filepath.Dir(manifest), 0700))
	require.NoError(t, os.WriteFile(manifest, nil, 0600))
	lookup := func(name string) (string, error) {
		switch name {
		case "code.exe":
			return "", errors.New("not found")
		case "code.cmd":
			return launcher, nil
		case want:
			return want, nil
		case "cursor.exe":
			return "", errors.New("not found")
		case "cursor.cmd":
			return filepath.Join(root, "cursor", "bin", "cursor.cmd"), nil
		default:
			return "", errors.New("not found")
		}
	}
	program, err := resolveWindowsProgram("code", lookup)
	require.NoError(t, err)
	require.Equal(t, want, program)
	_, err = resolveWindowsProgram("code.cmd", lookup)
	require.ErrorIs(t, err, ErrEditorConfiguration)
	_, err = resolveWindowsProgram("missing", lookup)
	require.Error(t, err)
	_, err = resolveWindowsProgram("cursor", lookup)
	require.Error(t, err)
}

func TestWindowsFallbackRejectsUnverifiedInstallations(t *testing.T) {
	for _, name := range []string{"code", "cursor"} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			launcher := filepath.Join(root, "other", name+".cmd")
			lookup := func(query string) (string, error) {
				if query == name+".cmd" {
					return launcher, nil
				}
				return "", errors.New("not found")
			}
			_, err := resolveWindowsProgram(name, lookup)
			require.Error(t, err)
			launcher = filepath.Join(root, "bin", name+".cmd")
			require.NoError(t, os.MkdirAll(filepath.Dir(launcher), 0700))
			require.NoError(t, os.WriteFile(launcher, nil, 0600))
			_, err = resolveWindowsProgram(name, lookup)
			require.Error(t, err)
			executable := "Code.exe"
			if name == "cursor" {
				executable = "Cursor.exe"
			}
			program := filepath.Join(root, executable)
			require.NoError(t, os.WriteFile(program, nil, 0600))
			_, err = resolveWindowsProgram(name, lookup)
			require.Error(t, err)
			manifest := filepath.Join(root, "resources", "app", "package.json")
			require.NoError(t, os.MkdirAll(filepath.Dir(manifest), 0700))
			require.NoError(t, os.WriteFile(manifest, nil, 0600))
			got, err := resolveWindowsProgram(name, lookup)
			require.NoError(t, err)
			require.Equal(t, program, got)
		})
	}
}

func TestWindowsTerminalEscapesCommandSeparator(t *testing.T) {
	file := `C:\work\--help; rm -rf x.go`
	got := escapeWindowsTerminalArgs([]string{"-w", "new", "new-tab", "--", "nvim", "+42", "--", file})
	require.Equal(t, []string{"-w", "new", "new-tab", "--", "nvim", "+42", "--", `C:\work\--help\; rm -rf x.go`}, got)
}
