package cli_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLinkInfoAndSelectedListFields(t *testing.T) {
	binary := buildDesktopBinary(t)
	root := t.TempDir()
	profile := filepath.Join(root, "profile")
	initializedProfile(t, profile)
	env := noDisplayEnv()
	run := func(body string, args ...string) string {
		t.Helper()
		out, stderr, code := cliCommand(binary, profile, body, env, args...)
		require.Equal(t, 0, code, stderr)
		return out
	}
	id := strings.TrimSpace(run("private body", "new", "Handoff", "--tag", "session"))
	link := "dotnote:" + id
	shortID := id[:8]
	require.Equal(t, link+"\n", run("", "link", shortID))
	require.Equal(t, link+"\n", run("", "link", "Handoff"))
	require.Equal(t, id+"\n", run("", "info", link, "--field", "id"))
	require.Equal(t, "Active\n", run("", "info", shortID, "--field", "status"))
	require.Equal(t, "[\"session\"]\n", run("", "info", shortID, "--field", "tags"))
	var metadata map[string]any
	require.NoError(t, json.Unmarshal([]byte(run("", "info", shortID, "--json")), &metadata))
	require.Equal(t, link, metadata["link"])
	for _, field := range []string{"body", "revisions", "origin"} {
		require.NotContains(t, metadata, field)
	}
	require.Equal(t, id+"\tHandoff\t"+link+"\n", run("", "ls", "title:Handoff", "--fields", "id,title,link"))
	require.JSONEq(t, `{"notes":[{"id":"`+id+`","link":"`+link+`"}]}`, run("", "ls", "title:Handoff", "--fields", "id,link", "--json"))
	require.JSONEq(t, `{"notes":[]}`, run("", "ls", "title:does-not-exist", "--fields", "id,link", "--json"))
	for _, args := range [][]string{
		{"info", shortID, "--field", "body"}, {"info", shortID, "--field", "id,title"},
		{"info", shortID, "--field", "id", "--json"}, {"ls", "--fields", "id,id"}, {"ls", "--copy"},
	} {
		_, stderr, code := cliCommand(binary, profile, "", env, args...)
		require.Equal(t, 2, code, stderr)
	}
	_, stderr, code := cliCommand(binary, profile, "", env, "link", "missing note")
	require.Equal(t, 3, code, stderr)

	clipboard := filepath.Join(root, "clipboard")
	require.NoError(t, os.WriteFile(filepath.Join(root, "wl-copy"), []byte("#!/bin/sh\ncat > \"$CLIPBOARD_FILE\"\n"), 0o700))
	t.Setenv("PATH", root+string(os.PathListSeparator)+os.Getenv("PATH"))
	env = append(noDisplayEnv(), "WAYLAND_DISPLAY=test", "CLIPBOARD_FILE="+clipboard)
	require.Empty(t, run("", "link", shortID, "--copy"))
	copied, err := os.ReadFile(clipboard)
	require.NoError(t, err)
	require.Equal(t, link, string(copied))
}

func TestHelpWorksWithoutAProfile(t *testing.T) {
	binary := buildDesktopBinary(t)
	profile := filepath.Join(t.TempDir(), "missing")
	for _, args := range [][]string{{"help"}, {"--help"}} {
		out, stderr, code := cliCommand(binary, profile, "", noDisplayEnv(), args...)
		require.Equal(t, 0, code, stderr)
		require.Contains(t, out, "Show note metadata")
	}
	for _, command := range []string{"ls", "link", "info", "open", "mcp"} {
		alias, stderr, code := cliCommand(binary, profile, "", noDisplayEnv(), "help", command)
		require.Equal(t, 0, code, stderr)
		flag, stderr, code := cliCommand(binary, profile, "", noDisplayEnv(), command, "--help")
		require.Equal(t, 0, code, stderr)
		require.Equal(t, alias, flag)
	}
	require.NoDirExists(t, profile)
}
