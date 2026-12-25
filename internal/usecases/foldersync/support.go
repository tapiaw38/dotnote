package foldersync

import (
	"errors"

	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"dotnote/internal/usecases/foldersync/engine"
)

func engineError(err error) apperrors.ApplicationError {
	var paused *engine.PausedError
	if errors.As(err, &paused) {
		return apperrors.NewApplicationError(mappings.FolderSyncPausedError, err).AddExtraFields(map[string]any{"notebookId": paused.NotebookID})
	}
	return apperrors.Wrap(mappings.FolderSyncUnexpectedError, err)
}
