package libraryio

import (
	"context"

	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

func changeLibrary(ctx context.Context, app *appcontext.Context, change func(*domain.Library) apperrors.ApplicationError) apperrors.ApplicationError {
	err := app.Repositories.Library.UpdateLibrary(ctx, func(lib *domain.Library) (bool, error) {
		return lib.Apply(app.Config.Now(), func(current *domain.Library) (bool, error) {
			if err := change(current); err != nil {
				return false, err
			}
			return true, nil
		})
	})
	return apperrors.Wrap(mappings.ImportSaveError, err)
}

func currentLibrary(ctx context.Context, app *appcontext.Context) (*domain.Library, apperrors.ApplicationError) {
	lib, err := app.Repositories.Library.GetLibrary(ctx)
	if err != nil {
		return nil, apperrors.NewApplicationError(mappings.LibraryLoadQueryError, err)
	}
	return lib, nil
}
