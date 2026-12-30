package cli_test

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"dotnote/internal/adapters/cli"
	"dotnote/internal/adapters/integrations/commandclient"
	"dotnote/internal/platform/bootstrap"
	"dotnote/internal/platform/config"
	"dotnote/internal/usecases/library"
	"dotnote/internal/usecases/profiledata"

	"github.com/stretchr/testify/require"
)

func seedDesktopWorkspace(t *testing.T, path string) {
	t.Helper()
	session := bootstrap.Open(config.Profile{Dir: path})
	require.NoError(t, session.LockError)
	defer session.Lock.Close()
	defer session.Context.Close()
	ctx := context.Background()
	bookID := "c0000000-0000-0000-0000-000000000001"
	_, err := session.Context.Usecases.Library.AddNotebook.Execute(ctx, library.AddNotebookInput{Notebook: library.NotebookFields{ID: bookID, Name: "Work"}})
	require.Nil(t, err)
	for _, note := range []library.NoteFields{
		{ID: "c0000000-0000-0000-0000-000000000002", Title: "scope-check inside", NotebookID: &bookID, Status: "Active"},
		{ID: "c0000000-0000-0000-0000-000000000003", Title: "scope-check outside", Status: "Active"},
	} {
		_, err := session.Context.Usecases.Library.CreateNote.Execute(ctx, library.CreateNoteInput{Note: note})
		require.Nil(t, err)
	}
	_, err = session.Context.Usecases.Profile.UpdateUIState.Execute(ctx, profiledata.UpdateUIStateInput{Patch: map[string]any{"workspaceId": bookID}})
	require.Nil(t, err)
}

func TestDesktopCommandSocket(t *testing.T) {
	binary := os.Getenv("DOTNOTE_REAL_APP")
	if binary == "" {
		t.Skip("set DOTNOTE_REAL_APP to test an isolated desktop process")
	}
	profile := filepath.Join(t.TempDir(), "profile")
	initializedProfile(t, profile)
	seedDesktopWorkspace(t, profile)
	holder := startHelper(t, "hold", filepath.Dir(profile), profile)
	ready(t, holder)
	cmd := exec.Command(binary, "--user-data-dir", profile)
	logPath := filepath.Join(t.TempDir(), "desktop.log")
	logs, err := os.Create(logPath)
	require.NoError(t, err)
	defer logs.Close()
	cmd.Stdout, cmd.Stderr = logs, logs
	cmd.Env = os.Environ()
	require.NoError(t, cmd.Start())
	t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
	time.Sleep(200 * time.Millisecond)
	stop(t, holder)
	client := commandclient.New(profile)
	var response commandclient.Response
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		response, err = client.Call(context.Background(), commandclient.Request{Action: "search"})
		if err == nil {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	logData, _ := os.ReadFile(logPath)
	require.NoError(t, err, string(logData))
	time.Sleep(time.Second)
	uiState, err := os.ReadFile(filepath.Join(profile, "ui-state.json"))
	require.NoError(t, err)
	require.Contains(t, string(uiState), "c0000000-0000-0000-0000-000000000001")
	secondCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	secondLaunch := exec.CommandContext(secondCtx, binary, "--user-data-dir", profile, "--toggle-window")
	secondLaunch.Env = os.Environ()
	started := time.Now()
	secondLog, secondErr := secondLaunch.CombinedOutput()
	if secondErr != nil {
		var exit *exec.ExitError
		require.ErrorAs(t, secondErr, &exit, string(secondLog))
		require.Equal(t, 1, exit.ExitCode(), string(secondLog))
	}
	require.Less(t, time.Since(started), 300*time.Millisecond, string(secondLog))
	require.Empty(t, response.Error)
	response, err = client.Call(context.Background(), commandclient.Request{Action: "search", Search: "during startup"})
	require.NoError(t, err)
	require.Contains(t, string(response.Data), "during startup")
	response, err = client.Call(context.Background(), commandclient.Request{Action: "search", Search: "scope-check"})
	require.NoError(t, err)
	var scoped library.SearchNotesOutput
	require.NoError(t, json.Unmarshal(response.Data, &scoped))
	require.Len(t, scoped.Data, 2)
	root := filepath.Dir(profile)
	first, second := filepath.Join(root, "repo-a"), filepath.Join(root, "repo-b")
	require.NoError(t, os.Mkdir(first, 0o700))
	require.NoError(t, os.Mkdir(second, 0o700))
	var outputs []string
	for _, cwd := range []string{first, second} {
		command := exec.Command(binary, "--user-data-dir", "../profile", "ls", "scope-check", "--json")
		command.Dir, command.Env = cwd, noDisplayEnv()
		output, runErr := command.CombinedOutput()
		require.NoError(t, runErr, string(output))
		outputs = append(outputs, string(output))
	}
	require.JSONEq(t, outputs[0], outputs[1])
	var listed struct {
		Notes []library.NoteOutputData `json:"notes"`
	}
	require.NoError(t, json.Unmarshal([]byte(outputs[0]), &listed))
	require.Len(t, listed.Notes, 2)
	newOutput, newError, newCode := cliCommand(binary, profile, "from stdin", noDisplayEnv(), "new", "CLI without workspace", "--json")
	require.Equal(t, 0, newCode, newError)
	var newResult struct {
		Note library.NoteOutputData `json:"note"`
	}
	require.NoError(t, json.Unmarshal([]byte(newOutput), &newResult))
	require.Nil(t, newResult.Note.NotebookID)
	_, err = (config.Profile{Dir: profile}).TryAcquireExistingLock()
	require.ErrorIs(t, err, config.ErrProfileInUse)
	executor := cli.NewExecutor(config.Profile{Dir: profile})
	response, err = executor.Call(context.Background(), commandclient.Request{Action: "create", Title: "desktop transport", Body: "start"})
	require.NoError(t, err)
	require.Empty(t, response.Error)
	id := createdID(t, response)
	var created library.CreateNoteOutput
	require.NoError(t, json.Unmarshal(response.Data, &created))
	require.Nil(t, created.Data.NotebookID)
	response, err = executor.Call(context.Background(), commandclient.Request{Action: "append", ID: id, Body: "+app"})
	require.NoError(t, err)
	require.Empty(t, response.Error)
	response, err = executor.Call(context.Background(), commandclient.Request{Action: "read", ID: id})
	require.NoError(t, err)
	require.Equal(t, "start\n+app", noteBody(t, response))
}
