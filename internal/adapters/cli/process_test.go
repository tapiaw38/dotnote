package cli_test

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"dotnote/internal/adapters/cli"
	"dotnote/internal/adapters/commandhandler"
	"dotnote/internal/adapters/commandsocket"
	"dotnote/internal/adapters/datasources/terminalsettings"
	"dotnote/internal/adapters/integrations/commandclient"
	"dotnote/internal/platform/bootstrap"
	"dotnote/internal/platform/config"
	"dotnote/internal/usecases/library"

	"github.com/stretchr/testify/require"
)

func TestCommandProcessHelper(t *testing.T) {
	role := os.Getenv("DOTNOTE_TEST_ROLE")
	if role == "" {
		return
	}
	profile, err := config.Resolve([]string{"--user-data-dir", os.Getenv("DOTNOTE_TEST_PROFILE")})
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	switch role {
	case "server", "server-delayed":
		session := bootstrap.Open(profile)
		if session.LockError != nil || session.RecoveryError != nil {
			fmt.Println("error:", session.LockError, session.RecoveryError)
			return
		}
		if role == "server-delayed" {
			fmt.Println("locked")
			time.Sleep(150 * time.Millisecond)
		}
		host := commandsocket.NewHost(profile.Dir, commandhandler.Handler{Library: session.Context.Usecases.Library, Terminal: session.Context.Usecases.Terminal})
		if err := host.Start(); err != nil {
			fmt.Println("error:", err)
			return
		}
		fmt.Println("ready")
		_, _ = bufio.NewReader(os.Stdin).ReadString('\n')
		host.Stop()
		_ = session.Context.Close()
		_ = session.Lock.Close()
	case "hold":
		lock, err := profile.TryAcquireExistingLock()
		if err != nil {
			fmt.Println("error:", err)
			return
		}
		fmt.Println("ready")
		_, _ = bufio.NewReader(os.Stdin).ReadString('\n')
		handler, closeLibrary, err := bootstrap.OpenCommand(context.Background(), profile)
		if err != nil {
			fmt.Println("error:", err)
			_ = lock.Close()
			return
		}
		response, err := handler.Call(context.Background(), commandclient.Request{Action: "create", Title: "during startup"})
		if err != nil || response.Error != "" {
			fmt.Println("error:", err, response.Error)
		}
		_ = closeLibrary()
		_ = lock.Close()
	case "call":
		var request commandclient.Request
		if err := json.Unmarshal([]byte(os.Getenv("DOTNOTE_TEST_REQUEST")), &request); err != nil {
			fmt.Println("error:", err)
			return
		}
		response, err := cli.NewExecutor(profile).Call(context.Background(), request)
		if err != nil {
			fmt.Println("error:", err)
			return
		}
		data, _ := json.Marshal(response)
		fmt.Println(string(data))
	}
}

type childProcess struct {
	cmd    *exec.Cmd
	input  *os.File
	reader *bufio.Reader
}

func startHelper(t *testing.T, role, cwd, profile string) childProcess {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^TestCommandProcessHelper$")
	cmd.Dir = cwd
	cmd.Env = append(os.Environ(), "DOTNOTE_TEST_ROLE="+role, "DOTNOTE_TEST_PROFILE="+profile)
	input, err := cmd.StdinPipe()
	require.NoError(t, err)
	output, err := cmd.StdoutPipe()
	require.NoError(t, err)
	require.NoError(t, cmd.Start())
	t.Cleanup(func() { _ = cmd.Process.Kill() })
	return childProcess{cmd: cmd, input: input.(*os.File), reader: bufio.NewReader(output)}
}

func ready(t *testing.T, child childProcess) {
	t.Helper()
	line, err := child.reader.ReadString('\n')
	require.NoError(t, err)
	require.Equal(t, "ready\n", line)
}

func stop(t *testing.T, child childProcess) {
	t.Helper()
	_, err := fmt.Fprintln(child.input, "stop")
	require.NoError(t, err)
	require.NoError(t, child.cmd.Wait())
}

func call(t *testing.T, cwd, profile string, request commandclient.Request) commandclient.Response {
	t.Helper()
	raw, err := json.Marshal(request)
	require.NoError(t, err)
	var output []byte
	for deadline := time.Now().Add(time.Minute); ; {
		cmd := exec.Command(os.Args[0], "-test.run=^TestCommandProcessHelper$")
		cmd.Dir = cwd
		cmd.Env = append(os.Environ(), "DOTNOTE_TEST_ROLE=call", "DOTNOTE_TEST_PROFILE="+profile, "DOTNOTE_TEST_REQUEST="+string(raw))
		output, err = cmd.CombinedOutput()
		require.NoError(t, err, string(output))
		if !strings.Contains(string(output), "error: "+config.ErrProfileInUse.Error()) || time.Now().After(deadline) {
			break
		}
	}
	line, _, _ := strings.Cut(string(output), "\n")
	var response commandclient.Response
	require.NoError(t, json.Unmarshal([]byte(line), &response), string(output))
	require.Empty(t, response.Error)
	return response
}

func initializedProfile(t *testing.T, path string) {
	t.Helper()
	session := bootstrap.Open(config.Profile{Dir: path})
	require.NoError(t, session.LockError)
	require.NoError(t, session.RecoveryError)
	require.NoError(t, terminalsettings.New(path).Save(true))
	require.NoError(t, session.Context.Close())
	require.NoError(t, session.Lock.Close())
}

func createdID(t *testing.T, response commandclient.Response) string {
	t.Helper()
	var output library.CreateNoteOutput
	require.NoError(t, json.Unmarshal(response.Data, &output))
	return output.Data.ID
}

func noteBody(t *testing.T, response commandclient.Response) string {
	t.Helper()
	var output library.GetNoteOutput
	require.NoError(t, json.Unmarshal(response.Data, &output))
	return output.Data.Body
}

func TestRealProcessesKeepProfilesAndWritesSeparate(t *testing.T) {
	root := t.TempDir()
	first, second := filepath.Join(root, "first"), filepath.Join(root, "second")
	one, two := filepath.Join(root, "repo-one"), filepath.Join(root, "repo-two")
	require.NoError(t, os.Mkdir(one, 0o700))
	require.NoError(t, os.Mkdir(two, 0o700))
	initializedProfile(t, first)
	initializedProfile(t, second)
	server := startHelper(t, "server", one, first)
	ready(t, server)
	created := call(t, one, "../first", commandclient.Request{Action: "create", Title: "first"})
	var firstNote library.CreateNoteOutput
	require.NoError(t, json.Unmarshal(created.Data, &firstNote))
	require.Nil(t, firstNote.Data.NotebookID)
	require.Nil(t, firstNote.Data.Origin)
	id1 := createdID(t, created)
	id2 := createdID(t, call(t, two, "../second", commandclient.Request{Action: "create", Title: "second"}))
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(2)
		go func(i int) {
			defer wg.Done()
			call(t, one, "../first", commandclient.Request{Action: "append", ID: id1, Body: fmt.Sprintf("A%02d\n", i)})
		}(i)
		go func(i int) {
			defer wg.Done()
			call(t, two, "../second", commandclient.Request{Action: "append", ID: id2, Body: fmt.Sprintf("B%02d\n", i)})
		}(i)
	}
	wg.Wait()
	search1 := call(t, one, "../first", commandclient.Request{Action: "search", Search: "first"})
	search2 := call(t, two, "../first", commandclient.Request{Action: "search", Search: "first"})
	require.JSONEq(t, string(search1.Data), string(search2.Data))
	readFirst := call(t, two, "../first", commandclient.Request{Action: "read", ID: id1})
	var firstAfterAppend library.GetNoteOutput
	require.NoError(t, json.Unmarshal(readFirst.Data, &firstAfterAppend))
	require.Nil(t, firstAfterAppend.Data.Origin)
	body1 := noteBody(t, readFirst)
	body2 := noteBody(t, call(t, one, "../second", commandclient.Request{Action: "read", ID: id2}))
	for i := 0; i < 10; i++ {
		require.Equal(t, 1, strings.Count(body1, fmt.Sprintf("A%02d\n", i)))
		require.Equal(t, 1, strings.Count(body2, fmt.Sprintf("B%02d\n", i)))
	}
	require.NotContains(t, body1, "B00")
	require.NotContains(t, body2, "A00")
	otherServer := startHelper(t, "server", two, second)
	ready(t, otherServer)
	call(t, two, "../first", commandclient.Request{Action: "append", ID: id1, Body: "first-only"})
	call(t, one, "../second", commandclient.Request{Action: "append", ID: id2, Body: "second-only"})
	require.Equal(t, body1+"first-only", noteBody(t, call(t, one, "../first", commandclient.Request{Action: "read", ID: id1})))
	require.Equal(t, body2+"second-only", noteBody(t, call(t, two, "../second", commandclient.Request{Action: "read", ID: id2})))
	stop(t, otherServer)
	stop(t, server)
	require.Equal(t, body1+"first-only", noteBody(t, call(t, one, "../first", commandclient.Request{Action: "read", ID: id1})))
	closedOne := call(t, one, "../first", commandclient.Request{Action: "search", Search: "first"})
	closedTwo := call(t, two, "../first", commandclient.Request{Action: "search", Search: "first"})
	require.JSONEq(t, string(closedOne.Data), string(closedTwo.Data))
}

func TestProfileAndPermissionFailClosed(t *testing.T) {
	root := t.TempDir()
	missing := filepath.Join(root, "missing")
	_, err := cli.NewExecutor(config.Profile{Dir: missing}).Call(context.Background(), commandclient.Request{Action: "search"})
	require.ErrorIs(t, err, bootstrap.ErrProfileNotInitialized)
	_, err = os.Stat(missing)
	require.True(t, errors.Is(err, os.ErrNotExist))
	profile := filepath.Join(root, "profile")
	initializedProfile(t, profile)
	require.NoError(t, terminalsettings.New(profile).Save(false))
	_, err = cli.NewExecutor(config.Profile{Dir: profile}).Call(context.Background(), commandclient.Request{Action: "search"})
	require.ErrorContains(t, err, "Preferences")
	server := startHelper(t, "server", root, profile)
	ready(t, server)
	response, err := cli.NewExecutor(config.Profile{Dir: profile}).Call(context.Background(), commandclient.Request{Action: "search"})
	require.NoError(t, err)
	require.Contains(t, response.Error, "Preferences")
	require.Empty(t, response.Data)
	stop(t, server)
}

func TestSecondAppDoesNotWaitForRunningOrStartingApp(t *testing.T) {
	for _, role := range []string{"server", "server-delayed"} {
		t.Run(role, func(t *testing.T) {
			root := t.TempDir()
			profile := filepath.Join(root, "profile")
			initializedProfile(t, profile)
			app := startHelper(t, role, root, profile)
			if role == "server" {
				ready(t, app)
			} else {
				line, err := app.reader.ReadString('\n')
				require.NoError(t, err)
				require.Equal(t, "locked\n", line)
			}
			start := time.Now()
			second := bootstrap.Open(config.Profile{Dir: profile})
			require.ErrorIs(t, second.LockError, config.ErrProfileInUse)
			require.Less(t, time.Since(start), 300*time.Millisecond)
			require.NoError(t, second.Context.Close())
			if role == "server-delayed" {
				ready(t, app)
			}
			stop(t, app)
		})
	}
}

func TestAppWaitsForFinishingCommand(t *testing.T) {
	root := t.TempDir()
	profile := filepath.Join(root, "profile")
	initializedProfile(t, profile)
	holder := startHelper(t, "hold", root, profile)
	ready(t, holder)
	app := startHelper(t, "server", root, profile)
	time.Sleep(200 * time.Millisecond)
	stop(t, holder)
	ready(t, app)
	result := call(t, root, profile, commandclient.Request{Action: "search", Search: "during startup"})
	var found library.SearchNotesOutput
	require.NoError(t, json.Unmarshal(result.Data, &found))
	require.Len(t, found.Data, 1)
	stop(t, app)
}
