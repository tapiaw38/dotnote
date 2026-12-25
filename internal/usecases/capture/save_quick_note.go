package capture

import (
	"context"
	"strings"

	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"dotnote/internal/usecases/library"

	"github.com/google/uuid"
)

//go:generate mockgen -source=save_quick_note.go -destination=mocks/save_quick_note_mock.go -package=mocks

type (
	SaveQuickNoteUsecase interface {
		Execute(context.Context, SaveQuickNoteInput) (*SaveQuickNoteOutput, apperrors.ApplicationError)
	}

	saveQuickNoteUsecase struct {
		contextFactory appcontext.Factory
	}

	SaveQuickNoteInput struct {
		Title      string
		Body       string
		NotebookID *string
	}

	SaveQuickNoteOutput struct {
		Data SavedNoteOutputData `json:"data"`
	}
)

func NewSaveQuickNoteUsecase(contextFactory appcontext.Factory) SaveQuickNoteUsecase {
	return &saveQuickNoteUsecase{contextFactory: contextFactory}
}

func (u *saveQuickNoteUsecase) Execute(ctx context.Context, input SaveQuickNoteInput) (*SaveQuickNoteOutput, apperrors.ApplicationError) {
	app := u.contextFactory()
	if strings.TrimSpace(input.Title) == "" && strings.TrimSpace(input.Body) == "" {
		return &SaveQuickNoteOutput{Data: SavedNoteOutputData{QuickNoteOutputData: QuickNoteOutputData{Discarded: true}}}, nil
	}
	if len(input.Body) > maxBodyBytes {
		return nil, apperrors.NewApplicationError(mappings.CaptureTooLargeError, nil)
	}
	title := quickTitle(input.Title, input.Body)
	created, err := library.NewCreateNoteUsecase(u.contextFactory).Execute(ctx, library.CreateNoteInput{Note: library.NoteFields{ID: uuid.NewString(), NotebookID: input.NotebookID, Title: title, Body: input.Body, Tags: []string{}, Status: string(domain.NoteStatusActive), UpdatedAt: float64(app.Config.Now().UnixMilli())}})
	if err != nil {
		return nil, err
	}
	saved := QuickNoteOutputData{ID: created.Data.ID, Title: title, NotebookID: input.NotebookID, Created: true}
	return &SaveQuickNoteOutput{Data: SavedNoteOutputData{QuickNoteOutputData: saved, Note: created.Data}}, nil
}
