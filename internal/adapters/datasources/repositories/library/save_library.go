package library

import (
	"context"

	"dotnote/internal/domain"
)

func (r *repository) SaveLibrary(ctx context.Context, lib *domain.Library) error {
	r.writeMu.Lock()
	defer r.writeMu.Unlock()
	return r.save(ctx, lib, nil)
}
