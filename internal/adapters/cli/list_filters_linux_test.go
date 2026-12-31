package cli_test

import (
	"encoding/json"
	"path/filepath"
	"testing"

	"dotnote/internal/usecases/library"
	"github.com/stretchr/testify/require"
)

func TestListWithFlags(t *testing.T) {
	binary := buildDesktopBinary(t)
	profile := filepath.Join(t.TempDir(), "profile")
	initializedProfile(t, profile)
	seedDesktopWorkspace(t, profile)
	env := noDisplayEnv()
	for _, args := range [][]string{
		{"new", "report one", "--notebook", "Work", "--tag", "Two words", "--tag", "draft"},
		{"new", "report two", "--notebook", "Work", "--tag", "Two words", "--tag", "draft"},
		{"new", "report wrong tag", "--notebook", "Work", "--tag", "Two words"},
		{"new", "report wrong notebook", "--tag", "Two words", "--tag", "draft"},
	} {
		_, stderr, code := cliCommand(binary, profile, "body", env, args...)
		require.Equal(t, 0, code, stderr)
	}
	filters := []string{"ls", "report -title:missing", "--notebook", "Work", "--tag", "Two words", "--tag", "draft", "--status", "aCtIvE", "--json"}
	for _, limit := range [][]string{nil, {"--limit", "1"}} {
		out, stderr, code := cliCommand(binary, profile, "", env, append(filters, limit...)...)
		require.Equal(t, 0, code, stderr)
		var result struct{ Notes []library.NoteOutputData }
		require.NoError(t, json.Unmarshal([]byte(out), &result))
		if limit == nil {
			require.Len(t, result.Notes, 2)
			require.GreaterOrEqual(t, result.Notes[0].UpdatedAt, result.Notes[1].UpdatedAt)
		} else {
			require.Len(t, result.Notes, 1)
		}
		for _, note := range result.Notes {
			require.Contains(t, []string{"report one", "report two"}, note.Title)
		}
	}
	for flag, value := range map[string]string{"--status": "unknown", "--limit": "0", "--tag": `draft" -tag:other`} {
		_, stderr, code := cliCommand(binary, profile, "", env, "ls", flag, value)
		require.Equal(t, 2, code, stderr)
		require.Contains(t, stderr, flag)
	}
	out, stderr, code := cliCommand(binary, profile, "", env, "ls", "--help")
	require.Equal(t, 0, code, stderr)
	require.Contains(t, out, "On hold")
	require.Contains(t, out, "Repeat to require all tags")
}
