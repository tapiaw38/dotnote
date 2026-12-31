package domain_test

import (
	"testing"

	"dotnote/internal/domain"

	"github.com/stretchr/testify/require"
)

func TestCodeFoldersForNotebook(t *testing.T) {
	rootID, childID := "root", "child"
	library := &domain.Library{Notebooks: []domain.Notebook{
		{ID: rootID},
		{ID: childID, ParentID: &rootID},
		{ID: "unrelated"},
	}}
	cases := map[string]struct {
		folders domain.CodeFolders
		linked  []domain.FolderBinding
		want    string
	}{
		"own":                 {folders: domain.CodeFolders{childID: "/own"}, want: "/own"},
		"inherited":           {folders: domain.CodeFolders{rootID: "/parent"}, want: "/parent"},
		"linked":              {folders: domain.CodeFolders{childID: "/own"}, linked: []domain.FolderBinding{{NotebookID: rootID, Folder: "/linked"}}, want: "/linked"},
		"paused link ignored": {linked: []domain.FolderBinding{{NotebookID: childID, Folder: "/paused", State: "paused"}}, want: ""},
		"missing":             {folders: domain.CodeFolders{"unrelated": "/other"}, want: ""},
	}
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			require.Equal(t, test.want, test.folders.ForNotebook(library, childID, test.linked))
		})
	}
}
