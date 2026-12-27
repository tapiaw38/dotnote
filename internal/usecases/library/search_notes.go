package library

import (
	"context"

	libraryRepo "dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
)

//go:generate mockgen -source=search_notes.go -destination=mocks/search_notes_mock.go -package=mocks

type (
	SearchNotesUsecase interface {
		Execute(context.Context, SearchNotesInput) (*SearchNotesOutput, apperrors.ApplicationError)
	}

	searchNotesUsecase struct {
		contextFactory appcontext.Factory
	}

	SearchNotesInput struct {
		NotebookID *string
		Search     string
		Tag        string
		Status     string
		PinnedOnly bool
		Order      string
	}

	SearchNotesOutput struct {
		Data  []NoteOutputData       `json:"data"`
		Terms []SearchTermOutputData `json:"terms"`
	}
)

func NewSearchNotesUsecase(contextFactory appcontext.Factory) SearchNotesUsecase {
	return &searchNotesUsecase{contextFactory: contextFactory}
}

func (u *searchNotesUsecase) Execute(ctx context.Context, input SearchNotesInput) (*SearchNotesOutput, apperrors.ApplicationError) {
	notes, err := searchNotes(ctx, u.contextFactory(), libraryRepo.ListNotesFilterOptions(input))
	if err != nil {
		return nil, err
	}
	return &SearchNotesOutput{Data: toNoteOutputDataList(notes), Terms: toSearchTermOutputDataList(input.Search)}, nil
}
