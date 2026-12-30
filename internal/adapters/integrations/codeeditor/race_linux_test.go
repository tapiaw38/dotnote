package codeeditor

import (
	"os"
	"path/filepath"
	"testing"

	"dotnote/internal/domain"

	"github.com/stretchr/testify/require"
)

func TestOpenRejectsFileReplacedAfterResolve(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "file.go")
	outside := filepath.Join(t.TempDir(), "outside.go")
	dir := t.TempDir()
	program := filepath.Join(dir, "editor")
	marker := filepath.Join(dir, "launched")
	require.NoError(t, os.WriteFile(file, []byte("inside"), 0600))
	require.NoError(t, os.WriteFile(outside, []byte("outside"), 0600))
	require.NoError(t, os.WriteFile(program, []byte("#!/bin/sh\ntouch \"$LAUNCHED\"\n"), 0700))
	t.Setenv("LAUNCHED", marker)
	launcher := launcher{}
	resolved, err := launcher.Resolve(root, false, domain.CodeLink{Path: "file.go", Line: 1})
	require.NoError(t, err)
	require.NoError(t, os.Remove(file))
	require.NoError(t, os.Symlink(outside, file))
	err = launcher.Open(domain.CodeEditorSettings{Editor: "custom", Command: `"` + program + `" {file}`}, resolved, 1)
	require.ErrorIs(t, err, ErrCodeFileUnavailable)
	require.NoFileExists(t, marker)
}

func TestOpenRejectsDifferentRegularFile(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "file.go")
	program := filepath.Join(t.TempDir(), "editor")
	require.NoError(t, os.WriteFile(file, []byte("original"), 0600))
	require.NoError(t, os.WriteFile(program, []byte("#!/bin/sh\nexit 0\n"), 0700))
	launcher := launcher{}
	resolved, err := launcher.Resolve(root, false, domain.CodeLink{Path: "file.go", Line: 1})
	require.NoError(t, err)
	require.NoError(t, os.Rename(file, file+".old"))
	require.NoError(t, os.WriteFile(file, []byte("replacement"), 0600))
	err = launcher.Open(domain.CodeEditorSettings{Editor: "custom", Command: `"` + program + `" {file}`}, resolved, 1)
	require.ErrorIs(t, err, ErrCodeFileUnavailable)
}
