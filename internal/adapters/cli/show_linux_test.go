package cli

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLessGetsDefaultOptionsOnlyWhenUnset(t *testing.T) {
	root := t.TempDir()
	pager := filepath.Join(root, "less")
	marker := filepath.Join(root, "marker")
	require.NoError(t, os.WriteFile(pager, []byte("#!/bin/sh\nprintf '%s' \"$LESS\" > \"$LESS_MARK\"\ncat\n"), 0o700))
	t.Setenv("PAGER", pager)
	t.Setenv("LESS_MARK", marker)
	t.Setenv("LESS", "temporary")
	out, err := os.Create(filepath.Join(root, "out"))
	require.NoError(t, err)
	defer out.Close()
	r := runner{stdout: out, stderr: out}
	require.NoError(t, os.Unsetenv("LESS"))
	require.NoError(t, r.page(context.Background(), "text"))
	value, err := os.ReadFile(marker)
	require.NoError(t, err)
	require.Equal(t, "FRX", string(value))
	t.Setenv("LESS", "-R")
	require.NoError(t, r.page(context.Background(), "text"))
	value, err = os.ReadFile(marker)
	require.NoError(t, err)
	require.Equal(t, "-R", string(value))
}
