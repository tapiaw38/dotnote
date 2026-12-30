package cli_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"dotnote/internal/usecases/library"
	"github.com/stretchr/testify/require"
	"golang.org/x/sys/unix"
)

func runPTYChild(t *testing.T, binary string, env []string, args ...string) (string, *os.ProcessState) {
	t.Helper()
	fd, err := unix.Open("/dev/ptmx", unix.O_RDWR|unix.O_NOCTTY, 0)
	require.NoError(t, err)
	master := os.NewFile(uintptr(fd), "pty-master")
	defer master.Close()
	require.NoError(t, unix.IoctlSetPointerInt(fd, unix.TIOCSPTLCK, 0))
	number, err := unix.IoctlGetInt(fd, unix.TIOCGPTN)
	require.NoError(t, err)
	slave, err := os.OpenFile(fmt.Sprintf("/dev/pts/%d", number), os.O_RDWR, 0)
	require.NoError(t, err)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, binary, args...)
	cmd.Env = env
	cmd.Stdin, cmd.Stdout, cmd.Stderr = slave, slave, slave
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true, Ctty: 0}
	output := make(chan []byte, 1)
	go func() { data, _ := io.ReadAll(master); output <- data }()
	_ = cmd.Run()
	_ = slave.Close()
	return string(<-output), cmd.ProcessState
}

func TestSignalsReachEditorAndPagerWithoutKillingParent(t *testing.T) {
	binary := buildDesktopBinary(t)
	root := t.TempDir()
	profile := filepath.Join(root, "profile")
	initializedProfile(t, profile)
	out, stderr, code := cliCommand(binary, profile, strings.Repeat("line\n\n", 40), noDisplayEnv(), "new", "signals", "--json")
	require.Equal(t, 0, code, stderr)
	var created struct {
		Note library.NoteOutputData `json:"note"`
	}
	require.NoError(t, json.Unmarshal([]byte(out), &created))
	for _, mode := range []string{"editor", "pager"} {
		for _, sig := range []string{"INT", "QUIT"} {
			t.Run(mode+"-"+sig, func(t *testing.T) {
				marker := filepath.Join(t.TempDir(), "signal")
				script := filepath.Join(t.TempDir(), "child")
				body := "#!/bin/sh\ntrap 'printf received > \"$SIGNAL_MARK\"; exit 23' " + sig + "\nkill -" + sig + " -\"$PPID\"\nsleep 2\n"
				require.NoError(t, os.WriteFile(script, []byte(body), 0o700))
				env := append(noDisplayEnv(), "SIGNAL_MARK="+marker, "TMPDIR="+root)
				args := []string{"--user-data-dir", profile, "edit", created.Note.ID}
				if mode == "editor" {
					env = append(env, "VISUAL="+script)
				} else {
					env = append(env, "PAGER="+script)
					args[2] = "show"
				}
				output, state := runPTYChild(t, binary, env, args...)
				require.NotNil(t, state)
				require.False(t, state.Sys().(syscall.WaitStatus).Signaled(), output)
				require.Equal(t, 1, state.ExitCode(), output)
				data, err := os.ReadFile(marker)
				require.NoError(t, err, output)
				require.Equal(t, "received", string(data))
				if mode == "editor" {
					require.Contains(t, output, "retained")
				}
			})
		}
	}
}
