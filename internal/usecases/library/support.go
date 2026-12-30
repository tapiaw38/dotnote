package library

import (
	"context"
	"errors"
	"time"

	libraryRepo "dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"dotnote/internal/platform/search"
)

const indexUnavailableMessage = "Search index is unavailable; using in-memory search."

func millis(at time.Time) float64 { return float64(at.UnixMilli()) }

func repositoryError(fallback mappings.ErrorDetails, err error) apperrors.ApplicationError {
	var invalid *libraryRepo.InvalidDataError
	switch {
	case err == nil:
		return nil
	case errors.As(err, &invalid):
		return apperrors.NewApplicationError(mappings.LibraryDataInvalidError, err)
	case errors.Is(err, libraryRepo.ErrNoteNotFound):
		return apperrors.NewApplicationError(mappings.NoteGetNotFoundError, err)
	}
	return apperrors.Wrap(fallback, err)
}

func getLibrary(ctx context.Context, app *appcontext.Context) (*domain.Library, apperrors.ApplicationError) {
	lib, err := app.Repositories.Library.GetLibrary(ctx)
	if err != nil {
		return nil, apperrors.NewApplicationError(mappings.LibraryLoadQueryError, err)
	}
	return lib, nil
}

func updateLibrary(ctx context.Context, app *appcontext.Context, fallback mappings.ErrorDetails, change func(*domain.Library) apperrors.ApplicationError) apperrors.ApplicationError {
	err := app.Repositories.Library.UpdateLibrary(ctx, func(lib *domain.Library) (bool, error) {
		if err := change(lib); err != nil {
			return false, err
		}
		return true, nil
	})
	return repositoryError(fallback, err)
}

func loadCurrentLibrary(ctx context.Context, app *appcontext.Context) (*domain.Library, apperrors.ApplicationError) {
	lib, err := getLibrary(ctx, app)
	if err != nil {
		return nil, err
	}
	now := app.Config.Now()
	if !lib.StaleActivityDay(now) && lib.Activity != nil {
		return lib, nil
	}
	var current *domain.Library
	saveErr := app.Repositories.Library.UpdateLibrary(ctx, func(latest *domain.Library) (bool, error) {
		current = latest
		stale, missing := latest.StaleActivityDay(now), latest.Activity == nil
		latest.RollActivityDay(now)
		latest.EnsureActivity(now)
		return stale || missing && len(latest.Activity) > 0, nil
	})
	if saveErr != nil {
		return nil, repositoryError(mappings.LibrarySaveError, saveErr)
	}
	return current, nil
}

func findNote(lib *domain.Library, id string) (*domain.Note, apperrors.ApplicationError) {
	note := lib.NoteByID(id)
	if note == nil {
		return nil, apperrors.NewApplicationError(mappings.NoteGetNotFoundError, nil)
	}
	return note, nil
}

func findNotebook(lib *domain.Library, id string) (*domain.Notebook, apperrors.ApplicationError) {
	book := lib.NotebookByID(id)
	if book == nil {
		return nil, apperrors.NewApplicationError(mappings.NotebookGetNotFoundError, nil)
	}
	return book, nil
}

func requireNotebook(lib *domain.Library, id *string) apperrors.ApplicationError {
	if id != nil && !lib.HasNotebook(*id) {
		return apperrors.NewApplicationError(mappings.NotebookGetNotFoundError, nil)
	}
	return nil
}

func mutateNote(ctx context.Context, app *appcontext.Context, id string, change func(*domain.Note, time.Time) apperrors.ApplicationError) (*domain.Note, apperrors.ApplicationError) {
	now := app.Config.Now()
	var saved domain.Note
	err := updateLibrary(ctx, app, mappings.NoteUpdateSaveError, func(lib *domain.Library) apperrors.ApplicationError {
		lib.RollActivityDay(now)
		lib.EnsureActivity(now)
		note, err := findNote(lib, id)
		if err != nil {
			return err
		}
		if err := change(note, now); err != nil {
			return err
		}
		lib.RecordEdit(id, now)
		saved = note.Clone()
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &saved, nil
}

func updateNoteText(ctx context.Context, app *appcontext.Context, id string, change func(*domain.Note) error) (*domain.Note, apperrors.ApplicationError) {
	var saved domain.Note
	err := app.Repositories.Library.UpdateNoteText(ctx, id, app.Config.Now(), func(note *domain.Note) error {
		if err := change(note); err != nil {
			return err
		}
		saved = note.Clone()
		return nil
	})
	if err != nil {
		return nil, repositoryError(mappings.NoteUpdateSaveError, err)
	}
	return &saved, nil
}

func createNote(ctx context.Context, app *appcontext.Context, note *domain.Note) apperrors.ApplicationError {
	return createNoteWithFallback(ctx, app, note, false)
}

func createNoteWithFallback(ctx context.Context, app *appcontext.Context, note *domain.Note, fallback bool) apperrors.ApplicationError {
	now := app.Config.Now()
	return updateLibrary(ctx, app, mappings.LibrarySaveError, func(lib *domain.Library) apperrors.ApplicationError {
		if fallback && note.NotebookID != nil && !lib.HasNotebook(*note.NotebookID) {
			note.NotebookID = nil
		}
		if lib.NoteByID(note.ID) != nil {
			return apperrors.NewApplicationError(mappings.NoteCreateConflictError, nil)
		}
		if note.CreatedAt == nil {
			created := millis(now)
			note.CreatedAt = &created
		}
		if note.UpdatedAt == 0 {
			note.UpdatedAt = millis(now)
		}
		lib.EnsureActivity(now)
		lib.Notes = append(lib.Notes, *note)
		lib.RecordCreation(now)
		return nil
	})
}

func searchNotes(ctx context.Context, app *appcontext.Context, filters libraryRepo.ListNotesFilterOptions) ([]domain.Note, apperrors.ApplicationError) {
	notes, err := app.Repositories.Library.ListNotes(ctx, filters)
	if err == nil {
		if notice := app.Repositories.Library.Notice(); notice != "" {
			app.Integrations.IndexStatus.Report(notice)
		}
		return notes, nil
	}
	if ctx.Err() == nil {
		app.Integrations.IndexStatus.Report(indexUnavailableMessage)
	}
	lib, loadErr := getLibrary(ctx, app)
	if loadErr != nil {
		return nil, loadErr
	}
	return search.VisibleNotes(lib, search.Options(filters)), nil
}

func noteFilter(id string) libraryRepo.GetNoteFilterOptions {
	return libraryRepo.GetNoteFilterOptions{ID: id}
}
