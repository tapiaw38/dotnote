package librarytest

import (
	"context"

	"dotnote/internal/domain"
	"dotnote/internal/usecases/library"
)

func (s *Service) LoadLibrary() (*domain.Library, error) {
	output, err := s.Usecases.LoadLibrary.Execute(context.Background(), library.LoadLibraryInput{})
	if err != nil {
		return nil, err
	}
	lib := decodeLibrary(output.Data)
	return &lib, nil
}

func (s *Service) LoadNote(id string) (*domain.Note, error) {
	output, err := s.Usecases.GetNote.Execute(context.Background(), library.GetNoteInput{NoteID: id})
	if err != nil {
		return nil, err
	}
	return note(&output.Data), nil
}

func (s *Service) SearchNotes(input library.SearchNotesInput) ([]domain.Note, error) {
	output, err := s.Usecases.SearchNotes.Execute(context.Background(), input)
	if err != nil {
		return nil, err
	}
	return decodeNotes(output.Data), nil
}

func (s *Service) SearchNotesOptions(query string) ([]domain.Note, error) {
	return s.SearchNotes(library.SearchNotesInput{Search: query, Order: "updated-desc"})
}

func (s *Service) OnIndexError(listener func(string)) { s.monitor.SetListener(listener) }

func (s *Service) IndexStatus() string {
	output, err := s.Usecases.IndexStatus.Execute(context.Background(), library.IndexStatusInput{})
	if err != nil {
		return ""
	}
	return output.Data
}
