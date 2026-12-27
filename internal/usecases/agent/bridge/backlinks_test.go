package bridge

import (
	"errors"
	"fmt"
	"testing"

	"dotnote/internal/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReadBacklinksOnlyShowsSharedNotes(t *testing.T) {
	shared, private := "shared", "private"
	note := func(id, notebook string) domain.Note {
		return domain.Note{ID: id, NotebookID: &notebook, Title: "Title " + id, Body: "body", Status: "Active"}
	}
	backlink := func(id, notebook string) BacklinkOutputData {
		return BacklinkOutputData{ID: id, Title: "Title " + id, NotebookID: notebook, Lines: []BacklinkLineOutputData{{Line: 1, Text: "link"}}}
	}
	notes := []domain.Note{note("target", shared), note("hidden", private)}
	found := []BacklinkOutputData{backlink("hidden", private)}
	for i := range 51 {
		id := fmt.Sprintf("linker-%02d", i)
		notes = append(notes, note(id, shared))
		found = append(found, backlink(id, shared))
	}
	cases := map[string]struct {
		linkers int
		hasMore bool
	}{
		"one":           {linkers: 1},
		"exactly fifty": {linkers: 50},
		"more":          {linkers: 51, hasMore: true},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			f := newAgentFixture(t, append([]domain.Note(nil), notes...)...)
			f.lib.data.NoteByID("hidden").NotebookID = &private
			var asked []string
			f.svc.SetBacklinks(func(noteID string, notebookIDs []string) ([]BacklinkOutputData, error) {
				assert.Equal(t, "target", noteID)
				asked = notebookIDs
				f.svc.Get()
				return append([]BacklinkOutputData(nil), found[:tc.linkers+1]...), nil
			})
			f.connect()

			result := f.call("read_backlinks", map[string]any{"noteId": "target"})

			assert.NotContains(t, asked, private)
			backlinks := result["backlinks"].([]BacklinkOutputData)
			assert.Len(t, backlinks, min(tc.linkers, 50))
			assert.Equal(t, tc.hasMore, result["hasMore"])
			for _, item := range backlinks {
				assert.NotEqual(t, "hidden", item.ID)
			}
		})
	}
}

func TestReadBacklinksRejectsUnsharedAndMissingNotesAlike(t *testing.T) {
	private := "private"
	f := newAgentFixture(t, domain.Note{ID: "hidden", NotebookID: &private, Title: "Hidden", Body: "x", Status: "Active"})
	f.lib.data.NoteByID("hidden").NotebookID = &private
	f.svc.SetBacklinks(func(string, []string) ([]BacklinkOutputData, error) {
		return nil, errors.New("must not be called")
	})
	f.connect()

	_, hidden := f.svc.Dispatch(f.session, "read_backlinks", map[string]any{"noteId": "hidden"})
	_, missing := f.svc.Dispatch(f.session, "read_backlinks", map[string]any{"noteId": "nothing"})

	require.Error(t, hidden)
	require.Error(t, missing)
	assert.Equal(t, missing.Error(), hidden.Error())
}

func TestReadBacklinksRechecksAccessAfterTheQuery(t *testing.T) {
	shared := "shared"
	f := newAgentFixture(t, domain.Note{ID: "target", NotebookID: &shared, Title: "T", Body: "x", Status: "Active"})
	f.svc.SetBacklinks(func(string, []string) ([]BacklinkOutputData, error) {
		f.svc.Close()
		return []BacklinkOutputData{}, nil
	})
	f.connect()

	_, err := f.svc.Dispatch(f.session, "read_backlinks", map[string]any{"noteId": "target"})

	require.Error(t, err)
}
