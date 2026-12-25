package library

import (
	"context"

	"dotnote/internal/adapters/datasources/libraryformat"
	"dotnote/internal/domain"
)

func (r *repository) UpdateLibrary(ctx context.Context, change func(*domain.Library) (bool, error)) error {
	r.writeMu.Lock()
	defer r.writeMu.Unlock()
	lib, err := r.GetLibrary(ctx)
	if err != nil {
		return err
	}
	changed, err := change(lib)
	if err != nil || !changed {
		return err
	}
	encoded, err := libraryformat.MarshalLibrary(lib)
	if err != nil {
		return err
	}
	if err := libraryformat.ValidateJSON(encoded); err != nil {
		return &InvalidDataError{Cause: err}
	}
	return r.save(ctx, lib)
}
