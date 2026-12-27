package library_test

import (
	"context"
	"path/filepath"
	"testing"

	libraryrepo "dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type expiringContext struct {
	context.Context
	checked bool
}

func expiresAfterTheFirstCheck() context.Context {
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	return &expiringContext{Context: canceled}
}

func (c *expiringContext) Err() error {
	if !c.checked {
		c.checked = true
		return nil
	}
	return context.Canceled
}

var indexedCalls = map[string]func(context.Context, libraryrepo.Repository) (int, error){
	"listing notes": func(ctx context.Context, repository libraryrepo.Repository) (int, error) {
		notes, err := repository.ListNotes(ctx, libraryrepo.ListNotesFilterOptions{Search: "needle"})
		return len(notes), err
	},
	"listing link candidates": func(ctx context.Context, repository libraryrepo.Repository) (int, error) {
		notes, err := repository.ListLinkCandidates(ctx, libraryrepo.ListLinkCandidatesFilterOptions{TargetID: "target"})
		return len(notes), err
	},
	"saving the library": func(ctx context.Context, repository libraryrepo.Repository) (int, error) {
		return 1, repository.SaveLibrary(ctx, linkedLibrary())
	},
}

func linkedLibrary() *domain.Library {
	return &domain.Library{Notebooks: []domain.Notebook{}, Notes: []domain.Note{{ID: "source", Title: "Source", Body: "needle [link](dotnote:target)", Status: domain.NoteStatusActive, Tags: []string{}}}}
}

func openLinkedLibrary(t *testing.T) libraryrepo.Repository {
	t.Helper()
	profile := t.TempDir()
	repository, err := libraryrepo.OpenRepository(context.Background(), profile, filepath.Join(profile, "notes.json"))
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, repository.Close()) })
	require.NoError(t, repository.Initialize(context.Background(), linkedLibrary()))
	return repository
}

func TestAnExpiredContextDoesNotMarkTheIndexAsBroken(t *testing.T) {
	for name, call := range indexedCalls {
		t.Run(name, func(t *testing.T) {
			repository := openLinkedLibrary(t)

			_, err := call(expiresAfterTheFirstCheck(), repository)

			assert.ErrorIs(t, err, context.Canceled)
			assert.Empty(t, repository.Notice())
		})
	}
}

func TestABrokenIndexFallsBackAndSaysSo(t *testing.T) {
	for _, name := range []string{"listing notes", "listing link candidates"} {
		t.Run(name, func(t *testing.T) {
			repository := openLinkedLibrary(t)
			_, err := libraryrepo.Database(repository).Exec(`DROP TABLE notes_fts`)
			require.NoError(t, err)

			found, err := indexedCalls[name](context.Background(), repository)

			require.NoError(t, err)
			assert.Equal(t, 1, found)
			assert.Equal(t, "Search index unavailable; using canonical SQLite scan.", repository.Notice())
		})
	}
}
