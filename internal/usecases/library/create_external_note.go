package library

import (
	"context"
	"strings"

	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"

	"github.com/google/uuid"
)

//go:generate mockgen -source=create_external_note.go -destination=mocks/create_external_note_mock.go -package=mocks

type (
	CreateExternalNoteUsecase interface {
		Execute(context.Context, CreateExternalNoteInput) (*CreateExternalNoteOutput, apperrors.ApplicationError)
	}

	createExternalNoteUsecase struct {
		contextFactory appcontext.Factory
	}

	CreateExternalNoteInput struct {
		ID         string
		NotebookID *string
		Title      string
		Body       string
		Tags       []string
		Status     string
		UpdatedAt  float64
	}

	CreateExternalNoteOutput struct {
		Data NoteOutputData `json:"data"`
	}
)

func NewCreateExternalNoteUsecase(contextFactory appcontext.Factory) CreateExternalNoteUsecase {
	return &createExternalNoteUsecase{contextFactory: contextFactory}
}

func (u *createExternalNoteUsecase) Execute(ctx context.Context, input CreateExternalNoteInput) (*CreateExternalNoteOutput, apperrors.ApplicationError) {
	app := u.contextFactory()
	now := millis(app.Config.Now())
	title := strings.TrimSpace(input.Title)
	if title == "" {
		return nil, apperrors.NewApplicationError(mappings.NoteTitleInvalidError, nil)
	}
	note := domain.Note{ID: input.ID, NotebookID: input.NotebookID, Title: title, Body: input.Body, Tags: append([]string{}, input.Tags...), Status: domain.NoteStatus(input.Status), UpdatedAt: input.UpdatedAt, CreatedAt: &now}
	if note.Status == "" {
		note.Status = domain.NoteStatusActive
	}
	if !note.Status.Valid() {
		return nil, apperrors.NewApplicationError(mappings.NoteStatusInvalidError, nil)
	}
	if note.ID == "" {
		note.ID = uuid.NewString()
	}
	if err := createNote(ctx, app, &note); err != nil {
		return nil, err
	}
	return &CreateExternalNoteOutput{Data: toNoteOutputData(note)}, nil
}
