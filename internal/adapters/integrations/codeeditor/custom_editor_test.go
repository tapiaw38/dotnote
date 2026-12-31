package codeeditor

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"dotnote/internal/domain"
	"dotnote/internal/platform/fsutil/fsutiltest"

	"github.com/stretchr/testify/require"
)

const fakeEditorOutput = "DOTNOTE_FAKE_EDITOR_OUTPUT"

func TestMain(m *testing.M) {
	if output := os.Getenv(fakeEditorOutput); output != "" {
		if err := recordArguments(output); err != nil {
			os.Exit(1)
		}
		return
	}
	os.Exit(m.Run())
}

func recordArguments(output string) error {
	data, err := json.Marshal(os.Args[1:])
	if err != nil {
		return err
	}
	if err := os.WriteFile(output+".partial", data, 0o600); err != nil {
		return err
	}
	return os.Rename(output+".partial", output)
}

func installFakeEditor(t *testing.T, dir string) string {
	t.Helper()
	executable, err := os.Executable()
	require.NoError(t, err)
	data, err := os.ReadFile(executable)
	require.NoError(t, err)
	program := filepath.Join(dir, "fake editor.exe")
	require.NoError(t, os.WriteFile(program, data, 0o700))
	return program
}

func TestCustomEditorReceivesLiteralFilenameArgument(t *testing.T) {
	for _, name := range []string{"--help; rm -rf x.go", "%PATH% & $HOME 'x' ^.go", literalFileName} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			output := filepath.Join(dir, "arguments")
			program := installFakeEditor(t, dir)
			t.Setenv(fakeEditorOutput, output)
			file := filepath.Join(dir, name)
			settings := domain.CodeEditorSettings{Editor: "custom", Command: `"` + program + `" --line {line} -- "{file}"`}
			require.NoError(t, os.WriteFile(file, []byte("body"), 0o600))
			resolved, err := resolveFile(dir, domain.CodeLink{Path: name, Line: 42})
			require.NoError(t, err)
			launcher := launcher{}
			require.NoError(t, launcher.Validate(settings))
			require.NoError(t, launcher.Open(settings, resolved, 42))
			require.Eventually(t, func() bool {
				_, err := os.Stat(output)
				return err == nil
			}, 10*time.Second, 10*time.Millisecond)
			data, err := os.ReadFile(output)
			require.NoError(t, err)
			var arguments []string
			require.NoError(t, json.Unmarshal(data, &arguments))
			require.Equal(t, []string{"--line", "42", "--", fsutiltest.Canonical(t, file)}, arguments)
		})
	}
}
