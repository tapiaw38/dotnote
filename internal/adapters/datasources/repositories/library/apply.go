package library

import (
	"context"
	"time"

	"dotnote/internal/domain"
)

func Apply(ctx context.Context, repository Repository, change func(*domain.Library) (bool, error)) error {
	return repository.UpdateLibrary(ctx, func(lib *domain.Library) (bool, error) {
		return lib.Apply(time.Now(), change)
	})
}
