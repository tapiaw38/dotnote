package codeeditor

import (
	"os"
	"path/filepath"
	"testing"

	"dotnote/internal/domain"
	"dotnote/internal/platform/fsutil/fsutiltest"

	"github.com/stretchr/testify/require"
)

func TestResolveCodeFile(t *testing.T) {
	root := t.TempDir()
	inside := filepath.Join(root, "space dir", `quote'and"colon:name.go`)
	require.NoError(t, os.MkdirAll(filepath.Dir(inside), 0o700))
	require.NoError(t, os.WriteFile(inside, []byte("package test"), 0o600))
	outside := filepath.Join(t.TempDir(), "outside.go")
	require.NoError(t, os.WriteFile(outside, []byte("package outside"), 0o600))
	link := filepath.Join(root, "escape.go")
	fsutiltest.Symlink(t, outside, link)
	folder := filepath.Join(root, "folder")
	require.NoError(t, os.Mkdir(folder, 0o700))
	cases := map[string]struct {
		path string
		want string
		fail bool
	}{
		"space quote colon": {path: "space dir/quote'and\"colon:name.go", want: inside},
		"leading option":    {path: "--help; rm -rf x.go", fail: true},
		"parent traversal":  {path: "../outside.go", fail: true},
		"nested traversal":  {path: "space dir/../../outside.go", fail: true},
		"absolute unix":     {path: outside, fail: true},
		"absolute windows":  {path: `C:\\Windows\\win.ini`, fail: true},
		"web protocol":      {path: "https://example.com/file.go", fail: true},
		"drive relative":    {path: `C:secret.txt`, fail: true},
		"UNC":               {path: `\\\\server\\share\\secret`, fail: true},
		"symlink escape":    {path: "escape.go", fail: true},
		"directory":         {path: "folder", fail: true},
		"missing":           {path: "missing.go", fail: true},
	}
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := ResolveCodeFile(root, domain.CodeLink{Path: test.path, Line: 42})
			if test.fail {
				require.ErrorIs(t, err, ErrCodeFileUnavailable)
				return
			}
			require.NoError(t, err)
			require.Equal(t, test.want, got)
		})
	}
}
