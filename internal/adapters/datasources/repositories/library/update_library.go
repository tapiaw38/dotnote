package library

import (
	"context"
	"database/sql"

	"dotnote/internal/adapters/datasources/libraryformat"
	"dotnote/internal/domain"
)

func (r *repository) UpdateLibrary(ctx context.Context, change func(*domain.Library) (bool, error)) error {
	return r.write(ctx, func(tx *sql.Tx) (*domain.Library, error) {
		lib, err := readLibrary(ctx, tx)
		if err != nil {
			return nil, err
		}
		changed, err := change(lib)
		if err != nil || !changed {
			return nil, err
		}
		encoded, err := libraryformat.MarshalLibrary(lib)
		if err != nil {
			return nil, err
		}
		if err := libraryformat.ValidateJSON(encoded); err != nil {
			return nil, &InvalidDataError{Cause: err}
		}
		return lib, nil
	})
}
