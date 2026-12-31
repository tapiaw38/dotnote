package cli_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEditSyncsBeforeEditorExits(t *testing.T) {
	binary := buildDesktopBinary(t)
	root := t.TempDir()
	profile := filepath.Join(root, "profile")
	initializedProfile(t, profile)
	env := noDisplayEnv()
	id, stderr, code := cliCommand(binary, profile, "original", env, "new", "Live edit")
	require.Equal(t, 0, code, stderr)
	editor := filepath.Join(root, "editor")
	require.NoError(t, os.WriteFile(editor, []byte(`#!/bin/sh
set -eu
wait_for_note() {
    retries=0
    while [ "$("$DOTNOTE_BIN" --user-data-dir "$DOTNOTE_PROFILE" cat 'Live edit')" != "$1" ]; do
        retries=$((retries+1))
        [ "$retries" -lt 80 ] || exit 7
        sleep 0.1
    done
}
printf 'first save' > "$1"
wait_for_note 'first save'
printf 'second save' > "$1.next"
mv "$1.next" "$1"
wait_for_note 'second save'
printf 'final save' > "$1"
`), 0o700))
	require.NotEmpty(t, id)
	env = append(env, "VISUAL="+editor, "DOTNOTE_BIN="+binary, "DOTNOTE_PROFILE="+profile)
	out, stderr, code := cliCommand(binary, profile, "", env, "edit", "Live edit")
	require.Equal(t, 0, code, stderr)
	require.Contains(t, out, "Saved:")
	out, stderr, code = cliCommand(binary, profile, "", env, "cat", "Live edit")
	require.Equal(t, 0, code, stderr)
	require.Equal(t, "final save", out)
}
