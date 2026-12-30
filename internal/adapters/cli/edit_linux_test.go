package cli_test

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"dotnote/internal/platform/bootstrap"
	"dotnote/internal/platform/config"
	"dotnote/internal/usecases/library"
	"dotnote/internal/usecases/profiledata"
	"github.com/stretchr/testify/require"
)

func cliCommand(binary, profile, input string, env []string, args ...string) (string, string, int) {
	cmd := exec.Command(binary, append([]string{"--user-data-dir", profile}, args...)...)
	cmd.Env = env
	cmd.Stdin = strings.NewReader(input)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	if err != nil {
		return stdout.String(), stderr.String(), cmd.ProcessState.ExitCode()
	}
	return stdout.String(), stderr.String(), 0
}

func setDefaultNotebook(t *testing.T, profile, value string) {
	t.Helper()
	session := bootstrap.Open(config.Profile{Dir: profile})
	require.NoError(t, session.LockError)
	defer session.Lock.Close()
	defer session.Context.Close()
	_, appErr := session.Context.Usecases.Profile.UpdateWorkspaceSettings.Execute(context.Background(), profiledata.UpdateWorkspaceSettingsInput{Patch: map[string]any{"defaultNotebook": value}})
	require.Nil(t, appErr)
}

func TestCreateAppendAndEditor(t *testing.T) {
	binary := buildDesktopBinary(t)
	root := t.TempDir()
	profile := filepath.Join(root, "profile")
	initializedProfile(t, profile)
	session := bootstrap.Open(config.Profile{Dir: profile})
	require.NoError(t, session.LockError)
	book := "f0000000-1111-2222-3333-444444444444"
	_, appErr := session.Context.Usecases.Library.AddNotebook.Execute(context.Background(), library.AddNotebookInput{Notebook: library.NotebookFields{ID: book, Name: "Work"}})
	require.Nil(t, appErr)
	require.NoError(t, session.Context.Close())
	require.NoError(t, session.Lock.Close())
	setDefaultNotebook(t, profile, book)
	env := noDisplayEnv()
	out, stderr, code := cliCommand(binary, profile, "base", env, "new", "draft", "--json", "--tag", "deploy")
	require.Equal(t, 0, code, stderr)
	var result struct {
		Note library.NoteOutputData `json:"note"`
	}
	require.NoError(t, json.Unmarshal([]byte(out), &result))
	require.NotNil(t, result.Note.NotebookID)
	require.Equal(t, book, *result.Note.NotebookID)
	require.Equal(t, []string{"deploy"}, result.Note.Tags)
	id := result.Note.ID
	out, stderr, code = cliCommand(binary, profile, "", env, "new", "explicit", "--notebook", "Work", "--json")
	require.Equal(t, 0, code, stderr)
	require.NoError(t, json.Unmarshal([]byte(out), &result))
	require.NotNil(t, result.Note.NotebookID)
	require.Equal(t, book, *result.Note.NotebookID)
	_, stderr, code = cliCommand(binary, profile, "", env, "new", "bad", "--notebook", "missing")
	require.Equal(t, 3, code, stderr)
	_, stderr, code = cliCommand(binary, profile, "tail", env, "append", id)
	require.Equal(t, 0, code, stderr)
	out, stderr, code = cliCommand(binary, profile, "", env, "cat", id)
	require.Equal(t, 0, code, stderr)
	require.Equal(t, "base\ntail", out)
	_, stderr, code = cliCommand(binary, profile, strings.Repeat("x", 4<<20), env, "append", id)
	require.Equal(t, 1, code)
	require.Contains(t, stderr, "4 MiB")
	out, stderr, code = cliCommand(binary, profile, "", env, "cat", id)
	require.Equal(t, 0, code, stderr)
	require.Equal(t, "base\ntail", out)
	setDefaultNotebook(t, profile, "missing")
	out, stderr, code = cliCommand(binary, profile, "", env, "new", "unfiled", "--json")
	require.Equal(t, 0, code, stderr)
	require.NoError(t, json.Unmarshal([]byte(out), &result))
	require.Nil(t, result.Note.NotebookID)

	editor := filepath.Join(root, "fake editor")
	script := "#!/bin/sh\n[ \"$1\" = '--wait' ] || exit 9\nprintf '%s' \"$2\" > \"$FILELOG\"\nstat -c %a \"$2\" > \"$PERMLOG\"\ncase \"$EDIT_MODE\" in\n save) printf 'saved text' > \"$2\";;\n newline) printf '\\n' >> \"$2\";;\n fail) printf 'recover me' > \"$2\"; exit 7;;\n conflict) printf rival | \"$DOTNOTE_BIN\" --user-data-dir \"$DOTNOTE_PROFILE\" append \"$NOTE_ID\"; printf 'mine' > \"$2\";;\nesac\n"
	require.NoError(t, os.WriteFile(editor, []byte(script), 0o700))
	fileLog, permLog := filepath.Join(root, "file"), filepath.Join(root, "perm")
	env = append(env, "TMPDIR="+root, "VISUAL="+"\""+editor+"\" --wait", "FILELOG="+fileLog, "PERMLOG="+permLog, "DOTNOTE_BIN="+binary, "DOTNOTE_PROFILE="+profile, "NOTE_ID="+id)
	for _, mode := range []string{"save", "noop", "newline", "fail", "conflict"} {
		t.Run(mode, func(t *testing.T) {
			before, _, beforeCode := cliCommand(binary, profile, "", env, "cat", id, "--json")
			require.Equal(t, 0, beforeCode)
			out, stderr, code := cliCommand(binary, profile, "", append(env, "EDIT_MODE="+mode), "edit", id)
			path, err := os.ReadFile(fileLog)
			require.NoError(t, err)
			perm, err := os.ReadFile(permLog)
			require.NoError(t, err)
			require.Equal(t, "600\n", string(perm))
			switch mode {
			case "save":
				require.Equal(t, 0, code, stderr)
				require.Contains(t, out, "lines")
				require.NoFileExists(t, string(path))
			case "noop", "newline":
				require.Equal(t, 0, code, stderr)
				require.Contains(t, out, "No changes")
				require.NoFileExists(t, string(path))
				after, _, afterCode := cliCommand(binary, profile, "", env, "cat", id, "--json")
				require.Equal(t, 0, afterCode)
				require.JSONEq(t, before, after)
			case "fail":
				require.Equal(t, 1, code)
				require.Contains(t, stderr, string(path))
				data, err := os.ReadFile(string(path))
				require.NoError(t, err)
				require.Equal(t, "recover me", string(data))
			case "conflict":
				require.Equal(t, 4, code, stderr)
				require.Contains(t, stderr, "draft (conflicted copy)")
				require.Regexp(t, `\([0-9a-f]{8}\)`, stderr)
				require.NoFileExists(t, string(path))
				body, _, got := cliCommand(binary, profile, "", env, "cat", id)
				require.Equal(t, 0, got)
				require.Equal(t, "saved text\nrival", body)
			}
		})
	}
}
