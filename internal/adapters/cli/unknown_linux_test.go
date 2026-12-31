package cli_test

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"dotnote/internal/adapters/cli"
	"dotnote/internal/adapters/integrations/commandclient"
	"dotnote/internal/platform/config"
	"github.com/stretchr/testify/require"
)

func TestDisconnectedMutationReportsUnknownInCLI(t *testing.T) {
	binary := buildDesktopBinary(t)
	profile := t.TempDir()
	listener, err := net.ListenUnix("unix", &net.UnixAddr{Name: filepath.Join(profile, "commands.sock"), Net: "unix"})
	require.NoError(t, err)
	defer listener.Close()
	received := make(chan commandclient.Request, 1)
	go func() {
		conn, err := listener.AcceptUnix()
		if err != nil {
			return
		}
		var request commandclient.Request
		_ = json.NewDecoder(conn).Decode(&request)
		_ = json.NewEncoder(conn).Encode(commandclient.Response{Data: json.RawMessage(`{"data":{"id":"id","candidates":[]}}`)})
		_ = conn.Close()
		conn, err = listener.AcceptUnix()
		if err != nil {
			return
		}
		_ = json.NewDecoder(conn).Decode(&request)
		received <- request
		_ = conn.Close()
	}()
	_, stderr, code := cliCommand(binary, profile, "once", noDisplayEnv(), "append", "note")
	require.Equal(t, 1, code)
	require.True(t, strings.Contains(strings.ToLower(stderr), "result is unknown"))
	require.Equal(t, "once", (<-received).Body)
	_, err = os.Stat(filepath.Join(profile, "dotnote.lock"))
	require.ErrorIs(t, err, os.ErrNotExist)
}

func TestDisconnectedMutationIsNotRetried(t *testing.T) {
	profile := t.TempDir()
	listener, err := net.ListenUnix("unix", &net.UnixAddr{Name: filepath.Join(profile, "commands.sock"), Net: "unix"})
	require.NoError(t, err)
	defer listener.Close()
	received := make(chan commandclient.Request, 1)
	go func() {
		conn, err := listener.AcceptUnix()
		if err != nil {
			return
		}
		var request commandclient.Request
		_ = json.NewDecoder(conn).Decode(&request)
		received <- request
		_ = conn.Close()
	}()
	_, err = cli.NewExecutor(config.Profile{Dir: profile}).Call(context.Background(), commandclient.Request{Action: "append", ID: "note", Body: "once"})
	require.True(t, errors.Is(err, commandclient.ErrOutcomeUnknown))
	require.Equal(t, "once", (<-received).Body)
	_, err = os.Stat(filepath.Join(profile, "dotnote.lock"))
	require.ErrorIs(t, err, os.ErrNotExist)
}
