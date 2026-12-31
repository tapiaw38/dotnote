package codeeditor

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"dotnote/internal/domain"
	"dotnote/internal/platform/fsutil/fsutiltest"

	"github.com/stretchr/testify/require"
	"golang.org/x/sys/windows"
)

func shortPath(t *testing.T, path string) string {
	t.Helper()
	long, err := windows.UTF16PtrFromString(path)
	require.NoError(t, err)
	buffer := make([]uint16, windows.MAX_LONG_PATH)
	length, err := windows.GetShortPathName(long, &buffer[0], uint32(len(buffer)))
	require.NoError(t, err)
	return windows.UTF16ToString(buffer[:length])
}

func TestCodeFolderRootTreatsPathSpellingsAsTheSameFolder(t *testing.T) {
	home := filepath.Join(t.TempDir(), "Long Home Folder")
	repo := filepath.Join(home, "Long Project Folder")
	linked := filepath.Join(repo, "Long Notes Folder")
	require.NoError(t, os.MkdirAll(filepath.Join(repo, ".git"), 0o700))
	require.NoError(t, os.MkdirAll(linked, 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(repo, "main.go"), []byte("package main"), 0o600))
	want := fsutiltest.Canonical(t, repo)
	spellings := map[string]func(string) string{
		"short": func(path string) string { return shortPath(t, path) },
		"upper": strings.ToUpper,
		"slash": filepath.ToSlash,
	}
	for name, spell := range spellings {
		t.Run(name, func(t *testing.T) {
			root, err := CodeFolderRoot(spell(linked), true, home)
			require.NoError(t, err)
			require.Equal(t, want, root)
			file, err := ResolveCodeFile(spell(repo), domain.CodeLink{Path: "main.go", Line: 1})
			require.NoError(t, err)
			require.Equal(t, filepath.Join(want, "main.go"), file)
			_, err = CodeFolderRoot(home, true, spell(home))
			require.ErrorIs(t, err, ErrCodeFileUnavailable)
			_, err = CodeFolderRoot(spell(home), false, home)
			require.ErrorIs(t, err, ErrCodeFileUnavailable)
		})
	}
}
