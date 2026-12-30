package codeeditor

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestResolveWindowsProgramUsesNativeSiblingForCodeLaunchers(t *testing.T) {
	root := t.TempDir()
	launcher := filepath.Join(root, "Microsoft VS Code", "bin", "code.cmd")
	want := filepath.Join(root, "Microsoft VS Code", "code.exe")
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

func TestWindowsTerminalEscapesCommandSeparator(t *testing.T) {
	file := `C:\work\--help; rm -rf x.go`
	got := escapeWindowsTerminalArgs([]string{"-w", "new", "new-tab", "--", "nvim", "+42", "--", file})
	require.Equal(t, []string{"-w", "new", "new-tab", "--", "nvim", "+42", "--", `C:\work\--help\; rm -rf x.go`}, got)
}
