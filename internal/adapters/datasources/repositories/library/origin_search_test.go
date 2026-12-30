package library_test

import (
	"context"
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
			{ID: "accent", NotebookID: &book, Title: "Accent", Tags: []string{}, Status: domain.NoteStatusActive, Origin: &domain.NoteOrigin{Project: "ÁREA", Branch: "fix/main-menu"}},
		},
	}
	require.NoError(t, repository.Repo.Initialize(context.Background(), library))
	queries := []string{"repo:api-pagos", "branch:\"feat/login_%\"", "repo:api-pagos -branch:main", "-repo:api-pagos", "repo:área", "repo:area", "branch:main", "-branch:main"}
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
	for query, expected := range map[string][]string{"repo:área": {"accent"}, "repo:area": {}, "branch:main": {}, "-branch:main": {"accent", "origin", "plain"}} {
		notes, err := repository.Repo.ListNotes(context.Background(), libraryrepo.ListNotesFilterOptions{Search: query})
		require.NoError(t, err)
		require.Equal(t, expected, noteIDs(notes), query)
	}
}

func noteIDs(notes []domain.Note) []string {
	ids := make([]string, len(notes))
	for index, note := range notes {
		ids[index] = note.ID
	}
	return ids
}
