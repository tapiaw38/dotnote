package terminal

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/usecases/library"

	"github.com/google/uuid"
)

//go:generate mockgen -source=create_note.go -destination=mocks/create_note_mock.go -package=mocks

type (
	CreateNoteUsecase interface {
		Execute(context.Context, CreateNoteInput) (*CreateNoteOutput, apperrors.ApplicationError)
	}
	createNoteUsecase struct{ factory appcontext.Factory }
	CreateNoteInput   struct {
		Title      string
		Body       string
		NotebookID *string
		Tags       []string
	}
	CreateNoteOutput struct {
		Data library.NoteOutputData `json:"data"`
	}
)

func NewCreateNoteUsecase(factory appcontext.Factory) CreateNoteUsecase {
	return &createNoteUsecase{factory: factory}
}

func (u *createNoteUsecase) Execute(ctx context.Context, input CreateNoteInput) (*CreateNoteOutput, apperrors.ApplicationError) {
	output, err := library.NewCreateNoteUsecase(u.factory).Execute(ctx, library.CreateNoteInput{Note: library.NoteFields{
		ID: uuid.NewString(), Title: input.Title, Body: input.Body, NotebookID: input.NotebookID, Tags: input.Tags, Status: "Active",
	}})
	if err != nil {
		return nil, err
	}
	return &CreateNoteOutput{Data: output.Data}, nil
}
