package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLibraryAddNotebook(t *testing.T) {
	parent := "parent"
	missing := "missing"
	cases := map[string]struct {
		book Notebook
		err  error
	}{
		"root":                    {Notebook{ID: "root", Name: "Root"}, nil},
		"child":                   {Notebook{ID: "child", Name: "Child", ParentID: &parent}, nil},
		"duplicate id":            {Notebook{ID: parent, Name: "Duplicate"}, ErrNotebookIDTaken},
		"missing parent":          {Notebook{ID: "child", ParentID: &missing}, ErrNotebookParentMissing},
		"duplicate checked first": {Notebook{ID: parent, ParentID: &missing}, ErrNotebookIDTaken},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			library := Library{Notebooks: []Notebook{{ID: parent, Name: "Parent"}}}
			err := library.AddNotebook(tc.book)
			if tc.err != nil {
				require.ErrorIs(t, err, tc.err)
				assert.Len(t, library.Notebooks, 1)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.book, *library.NotebookByID(tc.book.ID))
		})
	}
}
