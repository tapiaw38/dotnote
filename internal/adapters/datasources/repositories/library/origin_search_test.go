package library_test

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"

	libraryrepo "dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/domain"

	"github.com/stretchr/testify/require"
)

func TestOriginSearchMatchesIndexedAndCanonicalPaths(t *testing.T) {
	profile := t.TempDir()
	repository, err := openTest(profile, filepath.Join(profile, "notes.json"))
	require.NoError(t, err)
	defer repository.Close()
	book := "book"
	library := &domain.Library{
		Notebooks: []domain.Notebook{{ID: book, Name: "Book"}},
		Notes: []domain.Note{
			{ID: "origin", NotebookID: &book, Title: "Origin", Tags: []string{}, Status: domain.NoteStatusActive, Origin: &domain.NoteOrigin{Project: "api-pagos", Branch: "feat/login_%"}},
			{ID: "plain", NotebookID: &book, Title: "Plain", Tags: []string{}, Status: domain.NoteStatusActive},
			{ID: "accent", NotebookID: &book, Title: "Accent", Tags: []string{}, Status: domain.NoteStatusActive, Origin: &domain.NoteOrigin{Project: "ÁREA pagos", Branch: "fix/main-menu"}},
		},
	}
	for index := 0; index < 30; index++ {
		library.Notes = append(library.Notes, domain.Note{ID: fmt.Sprintf("newer-%02d", index), NotebookID: &book, Title: "Newer", Tags: []string{}, Status: domain.NoteStatusActive, UpdatedAt: float64(100 + index)})
	}
	for index := 0; index < 3; index++ {
		library.Notes = append(library.Notes, domain.Note{ID: fmt.Sprintf("main-%02d", index), NotebookID: &book, Title: "Main", Tags: []string{}, Status: domain.NoteStatusActive, UpdatedAt: float64(3 - index), Origin: &domain.NoteOrigin{Branch: "main"}})
	}
	require.NoError(t, repository.Repo.Initialize(context.Background(), library))
	queries := []string{"repo:api-pagos", "branch:\"feat/login_%\"", "repo:api-pagos -branch:main", "-repo:api-pagos", "repo:área", "repo:area", `repo:"área pagos"`, `repo:"área pagos" -branch:main`, `-branch:"feat/login_%"`, "branch:main", "-branch:main"}
	for _, query := range queries {
		indexed, err := repository.Repo.ListNotes(context.Background(), libraryrepo.ListNotesFilterOptions{Search: query})
		require.NoError(t, err)
		_, err = repository.DB.Exec(`INSERT OR REPLACE INTO meta(key,value) VALUES('fts_dirty','true')`)
		require.NoError(t, err)
		canonical, err := repository.Repo.ListNotes(context.Background(), libraryrepo.ListNotesFilterOptions{Search: query})
		require.NoError(t, err)
		require.Equal(t, noteIDs(indexed), noteIDs(canonical), query)
		_, err = repository.DB.Exec(`DELETE FROM meta WHERE key='fts_dirty'`)
		require.NoError(t, err)
	}
	for query, expected := range map[string][]string{"repo:área": {}, `repo:"área pagos"`: {"accent"}, "repo:area": {}, "branch:main": {"main-00", "main-01", "main-02"}, "-branch:main": {"accent", "newer-00", "newer-01", "newer-02", "newer-03", "newer-04", "newer-05", "newer-06", "newer-07", "newer-08", "newer-09", "newer-10", "newer-11", "newer-12", "newer-13", "newer-14", "newer-15", "newer-16", "newer-17", "newer-18", "newer-19", "newer-20", "newer-21", "newer-22", "newer-23", "newer-24", "newer-25", "newer-26", "newer-27", "newer-28", "newer-29", "origin", "plain"}} {
		notes, err := repository.Repo.ListNotes(context.Background(), libraryrepo.ListNotesFilterOptions{Search: query})
		require.NoError(t, err)
		require.ElementsMatch(t, expected, noteIDs(notes), query)
	}
}

func noteIDs(notes []domain.Note) []string {
	ids := make([]string, len(notes))
	for index, note := range notes {
		ids[index] = note.ID
	}
	return ids
}
