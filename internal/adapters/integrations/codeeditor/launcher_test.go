package codeeditor

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"dotnote/internal/domain"

	"github.com/stretchr/testify/require"
)

func TestParseCommand(t *testing.T) {
	cases := map[string]struct {
		input string
		want  []string
		fail  bool
	}{
		"spaces and quotes":       {input: `editor --title "A file" '{file}'`, want: []string{"editor", "--title", "A file", "{file}"}},
		"windows executable path": {input: `"C:\Program Files\editor.exe" -- {file}`, want: []string{`C:\Program Files\editor.exe`, "--", "{file}"}},
		"dangling quote":          {input: `editor "unfinished`, fail: true},
		"dangling escape":         {input: "editor \\", fail: true},
	}
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := parseCommand(test.input)
			if test.fail {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, test.want, got)
		})
	}
}

func TestTerminalCommandArguments(t *testing.T) {
	file := "/work/tree/--help; rm -rf x.go"
	cases := map[string][]string{
		"ghostty":        {"-e", "nvim", "+42", "--", file},
		"kitty":          {"nvim", "+42", "--", file},
		"wezterm":        {"start", "--always-new-process", "--", "nvim", "+42", "--", file},
		"alacritty":      {"-e", "nvim", "+42", "--", file},
		"gnome-terminal": {"--window", "--", "nvim", "+42", "--", file},
		"konsole":        {"--separate", "-e", "nvim", "+42", "--", file},
		"xterm":          {"-e", "nvim", "+42", "--", file},
	}
	for terminal, want := range cases {
		t.Run(terminal, func(t *testing.T) {
			require.Equal(t, want, terminalCommandArgs(terminal, 42, file))
		})
	}
}

func TestCustomEditorReceivesLiteralFilenameArgument(t *testing.T) {
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip(err)
	}
	dir := t.TempDir()
	output := filepath.Join(dir, "args")
	program := filepath.Join(dir, "fake editor")
	script := "#!/bin/sh\nprintf '%s\\n' \"$@\" > \"$OUTPUT\"\n"
	require.NoError(t, os.WriteFile(program, []byte(script), 0o700))
	t.Setenv("OUTPUT", output)
	file := filepath.Join(dir, `--help; rm -rf x.go`)
	settings := domain.CodeEditorSettings{Editor: "custom", Command: `"` + program + `" --line {line} -- "{file}"`}
	require.NoError(t, os.WriteFile(file, []byte("body"), 0600))
	resolved, err := resolveFile(dir, domain.CodeLink{Path: filepath.Base(file), Line: 42})
	require.NoError(t, err)
	launcher := launcher{}
	require.NoError(t, launcher.Validate(settings))
	require.NoError(t, launcher.Open(settings, resolved, 42))
	var data []byte
	for range 100 {
		data, _ = os.ReadFile(output)
		if len(data) > 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	require.Equal(t, "--line\n42\n--\n"+file+"\n", strings.ReplaceAll(string(data), "\r\n", "\n"))
}
