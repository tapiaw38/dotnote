package cli_test

import (
	"path/filepath"
	"testing"

	"dotnote/internal/adapters/integrations/commandclient"

	"github.com/stretchr/testify/require"
)

func TestOpenExitCodes(t *testing.T) {
	binary := buildDesktopBinary(t)
	root := t.TempDir()
	profile := filepath.Join(root, "profile")
	initializedProfile(t, profile)
	for range 2 {
		response := call(t, root, profile, commandclient.Request{Action: "create", Title: "Repeated"})
		require.Empty(t, response.Error)
	}
	address := "dotnote:01234567-89ab-cdef-0123-456789abcdef"
	cases := map[string]struct {
		args    []string
		code    int
		message string
	}{
		"missing title":              {args: []string{"open", "Nothing here"}, code: 3, message: "Note not found or ambiguous."},
		"ambiguous title":            {args: []string{"open", "Repeated"}, code: 3, message: "Repeated"},
		"missing reference":          {args: []string{"open"}, code: 2, message: "Usage: dotnote open <note>"},
		"arguments after an address": {args: []string{address, "--user-data-dir", profile}, code: 2, message: "must be the last argument"},
	}
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			_, stderr, code := cliCommand(binary, profile, "", noDisplayEnv(), test.args...)
			require.Equal(t, test.code, code, stderr)
			require.Contains(t, stderr, test.message)
		})
	}
	_, stderr, code := cliCommand(binary, filepath.Join(root, "missing"), "", noDisplayEnv(), "open", "Repeated")
	require.Equal(t, 1, code, stderr)
}
