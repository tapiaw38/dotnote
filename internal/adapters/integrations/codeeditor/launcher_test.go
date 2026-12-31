package codeeditor

import (
	"testing"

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
