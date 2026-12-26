package bridge

import (
	"context"

	libraryRepo "dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/domain"
)

type Library interface {
	Load() (*domain.Library, error)
	Update(func(*domain.Library) error) error
}

type repositoryLibrary struct{ repository libraryRepo.Repository }

func NewLibrary(repository libraryRepo.Repository) Library {
	return repositoryLibrary{repository: repository}
}

func (l repositoryLibrary) Load() (*domain.Library, error) {
	return l.repository.GetLibrary(context.Background())
}

func (l repositoryLibrary) Update(change func(*domain.Library) error) error {
	return libraryRepo.Apply(context.Background(), l.repository, func(lib *domain.Library) (bool, error) {
		return true, change(lib)
	})
}
