package cli_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"dotnote/internal/platform/bootstrap"
	"dotnote/internal/platform/config"
	"dotnote/internal/usecases/library"

	"github.com/stretchr/testify/require"
	"golang.org/x/sys/unix"
)

func buildDesktopBinary(t *testing.T) string {
	t.Helper()
	binary := filepath.Join(t.TempDir(), "dotnote")
	cmd := exec.Command("go", "build", "-tags", "production,webkit2_41", "-o", binary, "../../..")
	output, err := cmd.CombinedOutput()
	require.NoError(t, err, string(output))
	return binary
}

func noDisplayEnv() []string {
	var result []string
	for _, item := range os.Environ() {
		if !strings.HasPrefix(item, "DISPLAY=") && !strings.HasPrefix(item, "WAYLAND_DISPLAY=") {
			result = append(result, item)
		}
	}
	return result
}

func terminalOutput(t *testing.T, binary, profile string, args ...string) []byte {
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
	termios, err := unix.IoctlGetTermios(int(slave.Fd()), unix.TCGETS)
	require.NoError(t, err)
	termios.Oflag &^= unix.OPOST
	require.NoError(t, unix.IoctlSetTermios(int(slave.Fd()), unix.TCSETS, termios))
	cmd := exec.Command(binary, append([]string{"--user-data-dir", profile}, args...)...)
	cmd.Env = noDisplayEnv()
	cmd.Stdout, cmd.Stderr = slave, slave
	output := make(chan []byte, 1)
	go func() { data, _ := io.ReadAll(master); output <- data }()
	require.NoError(t, cmd.Run())
	require.NoError(t, slave.Close())
	return <-output
}

func TestShowPagerAndNonTerminal(t *testing.T) {
	binary := buildDesktopBinary(t)
	root := t.TempDir()
	profile := filepath.Join(root, "profile")
	initializedProfile(t, profile)
	session := bootstrap.Open(config.Profile{Dir: profile})
	require.NoError(t, session.LockError)
	id := "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa"
	_, appErr := session.Context.Usecases.Library.CreateNote.Execute(context.Background(), library.CreateNoteInput{Note: library.NoteFields{ID: id, Title: "Pager", Body: strings.Repeat("Long paragraph\n\n", 50), Status: "Active"}})
	require.Nil(t, appErr)
	require.NoError(t, session.Context.Close())
	require.NoError(t, session.Lock.Close())
	pager := filepath.Join(root, "fake pager")
	marker := filepath.Join(root, "pager-used")
	require.NoError(t, os.WriteFile(pager, []byte("#!/bin/sh\nprintf '%s' \"$1\" > \"$PAGER_MARK\"\ncat\n"), 0o700))
	t.Setenv("PAGER", "\""+pager+"\" --wait")
	t.Setenv("PAGER_MARK", marker)
	cmd := exec.Command(binary, "--user-data-dir", profile, "show", id)
	cmd.Env = noDisplayEnv()
	output, err := cmd.Output()
	require.NoError(t, err)
	require.Contains(t, string(output), "Long paragraph")
	require.NotContains(t, string(output), "\x1b")
	require.NoFileExists(t, marker)
	output = terminalOutput(t, binary, profile, "show", id)
	require.Contains(t, string(output), "Long paragraph")
	used, err := os.ReadFile(marker)
	require.NoError(t, err)
	require.Equal(t, "--wait", string(used))
}

func TestTerminalOutputAndHeadlessCommands(t *testing.T) {
	binary := buildDesktopBinary(t)
	profile := filepath.Join(t.TempDir(), "profile")
	initializedProfile(t, profile)
	malicious := "safe\x1b[31mred\x1b]52;c;YQ==\a\x1b]8;;https://example.invalid\aX\x1b]8;;\a\u009b31mend &#27;[31m &#x1b;]52;c;QQ==&#7; &#155;31m"
	body := "before\n" + malicious + "\nafter\n"
	session := bootstrap.Open(config.Profile{Dir: profile})
	require.NoError(t, session.LockError)
	book := "dddddddd-1111-2222-3333-444444444444"
	_, appErr := session.Context.Usecases.Library.AddNotebook.Execute(context.Background(), library.AddNotebookInput{Notebook: library.NotebookFields{ID: book, Name: malicious}})
	require.Nil(t, appErr)
	id := "aaaaaaaa-1111-2222-3333-444444444444"
	_, appErr = session.Context.Usecases.Library.CreateNote.Execute(context.Background(), library.CreateNoteInput{Note: library.NoteFields{ID: id, Title: malicious, Body: body, Tags: []string{malicious, "deploy"}, NotebookID: &book, Status: "Active"}})
	require.Nil(t, appErr)
	for _, duplicateID := range []string{"cccccccc-1111-2222-3333-444444444444", "eeeeeeee-1111-2222-3333-444444444444"} {
		_, appErr = session.Context.Usecases.Library.CreateNote.Execute(context.Background(), library.CreateNoteInput{Note: library.NoteFields{ID: duplicateID, Title: "duplicate", Body: "secret text", Status: "Active"}})
		require.Nil(t, appErr)
	}
	require.NoError(t, session.Context.Close())
	require.NoError(t, session.Lock.Close())
	cmd := exec.Command(binary, "--user-data-dir", profile, "cat", id)
	cmd.Env = noDisplayEnv()
	raw, err := cmd.Output()
	require.NoError(t, err)
	require.Equal(t, []byte(body), raw)
	cmd = exec.Command(binary, "--user-data-dir", profile, "ls", "tag:deploy", "--json")
	cmd.Env = noDisplayEnv()
	listed, err := cmd.Output()
	require.NoError(t, err)
	var result struct {
		Notes []library.NoteOutputData `json:"notes"`
	}
	require.NoError(t, json.Unmarshal(listed, &result))
	require.Len(t, result.Notes, 1)
	require.Equal(t, id, result.Notes[0].ID)
	cmd = exec.Command(binary, "--user-data-dir", profile, "ls", "no-such-match-8af25ff3")
	cmd.Env = noDisplayEnv()
	empty, err := cmd.Output()
	require.NoError(t, err)
	require.Empty(t, empty)
	cmd = exec.Command(binary, "--user-data-dir", profile, "cat", "duplicate")
	cmd.Env = noDisplayEnv()
	var errorsOut bytes.Buffer
	cmd.Stderr = &errorsOut
	raw, err = cmd.Output()
	require.Error(t, err)
	require.Equal(t, 3, cmd.ProcessState.ExitCode())
	require.Empty(t, raw)
	require.Contains(t, errorsOut.String(), "cccccccc")
	require.Contains(t, errorsOut.String(), "eeeeeeee")
	require.NotContains(t, errorsOut.String(), "secret text")
	for _, args := range [][]string{{"ls"}, {"ls", "--json"}, {"cat", id}, {"cat", id, "--json"}} {
		output := terminalOutput(t, binary, profile, args...)
		require.NotContains(t, output, byte(0x1b))
		require.NotContains(t, string(output), "\u009b")
		require.NotContains(t, output, byte(0x07))
		require.False(t, bytes.Contains(output, []byte("\x1b]52")))
	}
	t.Setenv("NO_COLOR", "1")
	shown := terminalOutput(t, binary, profile, "show", id)
	require.NotContains(t, string(shown), "\x1b")
	require.NotContains(t, string(shown), "\u009b")
	cmd = exec.Command(binary, "--help")
	cmd.Env = noDisplayEnv()
	help, err := cmd.Output()
	require.NoError(t, err)
	require.Contains(t, string(help), "Usage:")
	cmd = exec.Command(binary, "cat", "--help")
	cmd.Env = noDisplayEnv()
	help, err = cmd.Output()
	require.NoError(t, err)
	require.Contains(t, string(help), "cat <note>")
	session = bootstrap.Open(config.Profile{Dir: profile})
	require.NoError(t, session.LockError)
	_, appErr = session.Context.Usecases.Library.CreateNote.Execute(context.Background(), library.CreateNoteInput{Note: library.NoteFields{ID: "bbbbbbbb-1111-2222-3333-444444444444", Title: "large", Body: strings.Repeat("x", 1<<20), Status: "Active"}})
	require.Nil(t, appErr)
	require.NoError(t, session.Context.Close())
	require.NoError(t, session.Lock.Close())
	producer := exec.Command(binary, "--user-data-dir", profile, "ls", "--json")
	producer.Env = noDisplayEnv()
	pipe, err := producer.StdoutPipe()
	require.NoError(t, err)
	var stderr bytes.Buffer
	producer.Stderr = &stderr
	consumer := exec.Command("head", "-c", "1")
	consumer.Stdin = pipe
	require.NoError(t, producer.Start())
	require.NoError(t, consumer.Run())
	_ = pipe.Close()
	_ = producer.Wait()
	require.Empty(t, stderr.String())
}
