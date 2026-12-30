package codeeditor

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"dotnote/internal/domain"

	"github.com/stretchr/testify/require"
)

func TestCustomCommandRejectsInterpretersAndProgramPlaceholders(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"sh", "bash", "zsh", "fish", "dash", "ksh", "csh", "tcsh", "nu", "env", "xargs", "cmd", "powershell", "pwsh", "wsl", "python3.12", "node", "deno", "bun", "ruby", "perl", "php", "lua", "osascript", "open", "xdg-open", "start"} {
		t.Run(name, func(t *testing.T) {
			program := filepath.Join(dir, strings.ToUpper(name)+".exe")
			require.NoError(t, os.WriteFile(program, []byte(""), 0700))
			_, err := customCommand(domain.CodeEditorSettings{Command: `"` + program + `" -c "touch {file}"`})
			require.Error(t, err)
		})
	}
	for _, name := range []string{"editor-{file}", "editor-{line}"} {
		program := filepath.Join(dir, name)
		require.NoError(t, os.WriteFile(program, nil, 0700))
		_, err := customCommand(domain.CodeEditorSettings{Command: `"` + program + `" {file}`})
		require.Error(t, err)
	}
}
