package codeeditor

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestResolveWindowsProgramRejectsScriptLaunchers(t *testing.T) {
	lookupCalls := 0
	lookup := func(name string) (string, error) {
		lookupCalls++
		if name == "code.exe" {
			return `C:\Program Files\Code.exe`, nil
		}
		return "", errors.New("not found")
	}
	program, err := resolveWindowsProgram("code", lookup)
	require.NoError(t, err)
	require.Equal(t, `C:\Program Files\Code.exe`, program)
	_, err = resolveWindowsProgram("code.cmd", lookup)
	require.ErrorIs(t, err, ErrEditorConfiguration)
	require.Equal(t, 1, lookupCalls)
	_, err = resolveWindowsProgram("missing", lookup)
	require.Error(t, err)
}

func TestWindowsTerminalEscapesCommandSeparator(t *testing.T) {
	file := `C:\work\--help; rm -rf x.go`
	got := escapeWindowsTerminalArgs([]string{"-w", "new", "new-tab", "--", "nvim", "+42", "--", file})
	require.Equal(t, []string{"-w", "new", "new-tab", "--", "nvim", "+42", "--", `C:\work\--help\; rm -rf x.go`}, got)
}
