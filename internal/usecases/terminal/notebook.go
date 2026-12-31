package terminal

import (
	"context"
	"strings"

	"dotnote/internal/domain"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"dotnote/internal/usecases/profiledata"
)

func (u *createNoteUsecase) resolveNotebook(ctx context.Context, input CreateNoteInput) (*string, apperrors.ApplicationError) {
	if input.NotebookID != nil {
		return input.NotebookID, nil
	}
	reference := input.NotebookReference
	if reference == nil {
		settings, err := profiledata.NewGetWorkspaceSettingsUsecase(u.factory).Execute(ctx, profiledata.GetWorkspaceSettingsInput{})
		if err != nil {
			return nil, err
		}
		reference = settings.Data.DefaultNotebook
		if reference == nil || *reference == "" {
			return nil, nil
		}
	}
	lib, err := u.factory().Repositories.Library.GetLibrary(ctx)
	if err != nil {
		return nil, apperrors.NewApplicationError(mappings.LibraryLoadQueryError, err)
	}
	if input.NotebookReference == nil {
		if lib.HasNotebook(*reference) {
			return reference, nil
		}
		return nil, nil
	}
	id := resolveNotebookReference(lib.Notebooks, *reference)
	if id == "" {
		return nil, apperrors.NewApplicationError(mappings.NotebookResolveNotFoundError, nil)
	}
	return &id, nil
}

func resolveNotebookReference(notebooks []domain.Notebook, reference string) string {
	if strings.TrimSpace(reference) == "" {
		return ""
	}
	for _, notebook := range notebooks {
		if notebook.ID == reference {
			return notebook.ID
		}
	}
	var match string
	for _, notebook := range notebooks {
		if notebook.Name == reference || (len(reference) >= 4 && strings.HasPrefix(notebook.ID, reference)) {
			if match != "" {
				return ""
			}
			match = notebook.ID
		}
	}
	return match
}
