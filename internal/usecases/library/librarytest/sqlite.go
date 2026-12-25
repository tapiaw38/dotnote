package librarytest

import (
	"context"
	"path/filepath"
	"testing"

	libraryRepo "dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/adapters/datasources/templates"
)

func OpenSQLite(t testing.TB, profileDir, notesPath string) libraryRepo.Repository {
	t.Helper()
	repository, err := libraryRepo.OpenRepository(context.Background(), profileDir, notesPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = repository.Close() })
	if err := repository.Initialize(context.Background(), templates.StarterLibrary()); err != nil {
		t.Fatal(err)
	}
	return repository
}

type Store struct {
	libraryRepo.Repository
}

func OpenStore(t testing.TB, profileDir string) *Store {
	t.Helper()
	return &Store{Repository: OpenSQLite(t, profileDir, filepath.Join(profileDir, "notes.json"))}
}

func (s *Store) Seed(data []byte) error {
	return s.Repository.WriteRaw(context.Background(), data)
}
