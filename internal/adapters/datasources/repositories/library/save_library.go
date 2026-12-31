package library

import (
	"context"
	"database/sql"

	"dotnote/internal/adapters/datasources/libraryformat"
	"dotnote/internal/domain"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

func (r *repository) SaveLibrary(ctx context.Context, lib *domain.Library) error {
	if lib == nil {
		return apperrors.NewApplicationError(mappings.LibraryEmptyInvalidError, nil)
	}
	if len(lib.Notes) <= 5000 {
		encoded, err := libraryformat.MarshalLibrary(lib)
		if err != nil {
			return err
		}
		if err := libraryformat.ValidateJSON(encoded); err != nil {
			return err
		}
	}
	return r.write(ctx, func(*sql.Tx) (*domain.Library, error) { return lib, nil })
}
