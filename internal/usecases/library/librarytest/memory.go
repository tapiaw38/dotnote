package librarytest

import (
	"context"
	"errors"
	"time"

	libraryRepo "dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/domain"
	"dotnote/internal/platform/search"
)

type Memory struct {
	libraryRepo.Repository
	Library  *domain.Library
	FailSave bool
	Saves    int
}

func (m *Memory) GetLibrary(context.Context) (*domain.Library, error) { return m.Library, nil }

func (m *Memory) SaveLibrary(_ context.Context, lib *domain.Library) error {
	if m.FailSave {
		return errors.New("save failed")
	}
	m.Saves++
	m.Library = lib
	return nil
}

func (m *Memory) UpdateLibrary(ctx context.Context, change func(*domain.Library) (bool, error)) error {
	changed, err := change(m.Library)
	if err != nil || !changed {
		return err
	}
	return m.SaveLibrary(ctx, m.Library)
}

func (m *Memory) UpdateNoteText(ctx context.Context, id string, now time.Time, change func(*domain.Note) error) error {
	return m.UpdateLibrary(ctx, func(lib *domain.Library) (bool, error) {
		lib.RollActivityDay(now)
		lib.EnsureActivity(now)
		note := lib.NoteByID(id)
		if note == nil {
			return false, libraryRepo.ErrNoteNotFound
		}
		if err := change(note); err != nil {
			return false, err
		}
		lib.RecordEdit(id, now)
		return true, nil
	})
}

func (m *Memory) GetNote(_ context.Context, filters libraryRepo.GetNoteFilterOptions) (*domain.Note, error) {
	return m.Library.NoteByID(filters.ID), nil
}

func (m *Memory) ListNotes(_ context.Context, filters libraryRepo.ListNotesFilterOptions) ([]domain.Note, error) {
	return search.VisibleNotes(m.Library, search.Options(filters)), nil
}

func (m *Memory) ListLinkCandidates(context.Context, libraryRepo.ListLinkCandidatesFilterOptions) ([]domain.Note, error) {
	notes := []domain.Note{}
	for _, note := range m.Library.Notes {
		if note.DeletedAt == nil {
			notes = append(notes, note)
		}
	}
	return notes, nil
}

func (m *Memory) Notice() string { return "" }
