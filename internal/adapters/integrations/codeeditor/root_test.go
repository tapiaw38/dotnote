package codeeditor

import (
	"os"
	"path/filepath"
	"testing"

	"dotnote/internal/domain"
	"dotnote/internal/platform/fsutil/fsutiltest"

	"github.com/stretchr/testify/require"
)

func TestCodeFolderRoot(t *testing.T) {
	home := t.TempDir()
	linked := filepath.Join(home, "project", "linked")
	homeLinked := filepath.Join(home, "root-linked")
	repo := filepath.Join(home, "project")
	codeFile := filepath.Join(repo, "src", "main.go")
	secret := filepath.Join(home, ".ssh", "id_rsa")
	require.NoError(t, os.MkdirAll(filepath.Join(home, ".git"), 0o700))
	require.NoError(t, os.MkdirAll(filepath.Join(repo, ".git"), 0o700))
	require.NoError(t, os.MkdirAll(filepath.Join(home, "manual"), 0o700))
	require.NoError(t, os.MkdirAll(filepath.Dir(codeFile), 0o700))
	require.NoError(t, os.MkdirAll(filepath.Dir(secret), 0o700))
	require.NoError(t, os.MkdirAll(linked, 0o700))
	require.NoError(t, os.MkdirAll(homeLinked, 0o700))
	require.NoError(t, os.WriteFile(codeFile, []byte("package test"), 0o600))
	require.NoError(t, os.WriteFile(secret, []byte("secret"), 0o600))
	cases := map[string]struct {
		folder string
		linked bool
		want   string
		fail   string
	}{
		"linked uses repository root":            {folder: linked, linked: true, want: fsutiltest.Canonical(t, repo)},
		"manual folder is exact root":            {folder: linked, want: fsutiltest.Canonical(t, linked)},
		"home git is never a repo root":          {folder: homeLinked, linked: true, want: fsutiltest.Canonical(t, homeLinked)},
		"manual folder under home is exact root": {folder: filepath.Join(home, "manual"), want: fsutiltest.Canonical(t, filepath.Join(home, "manual"))},
		"home itself is refused":                 {folder: home, linked: true, fail: "root"},
	}
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			root, err := CodeFolderRoot(test.folder, test.linked, home)
			if test.fail != "" {
				require.ErrorIs(t, err, ErrCodeFileUnavailable)
				return
			}
			require.NoError(t, err)
			require.Equal(t, test.want, root)
		})
	}
	homeRoot, err := CodeFolderRoot(homeLinked, true, home)
	require.NoError(t, err)
	_, err = ResolveCodeFile(homeRoot, domain.CodeLink{Path: ".ssh/id_rsa", Line: 1})
	require.ErrorIs(t, err, ErrCodeFileUnavailable)
	_, err = ResolveCodeFile(repo, domain.CodeLink{Path: "src/main.go", Line: 1})
	require.NoError(t, err)
}
