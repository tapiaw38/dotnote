package publish

import (
	"context"

	"dotnote/internal/adapters/integrations/github"
	"dotnote/internal/usecases/library"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

//go:generate mockgen -source=unpublish.go -destination=mocks/unpublish_mock.go -package=mocks

type (
	UnpublishUsecase interface {
		Execute(context.Context, UnpublishInput) (*UnpublishOutput, apperrors.ApplicationError)
	}

	unpublishUsecase struct {
		contextFactory appcontext.Factory
	}

	UnpublishInput struct {
		NoteID string
	}

	UnpublishOutput struct {
		Data library.NoteOutputData `json:"data"`
	}
)

func NewUnpublishUsecase(contextFactory appcontext.Factory) UnpublishUsecase {
	return &unpublishUsecase{contextFactory: contextFactory}
}

func (u *unpublishUsecase) Execute(ctx context.Context, input UnpublishInput) (*UnpublishOutput, apperrors.ApplicationError) {
	app := u.contextFactory()
	token, appErr := connectedToken(app)
	if appErr != nil {
		return nil, appErr
	}
	note, appErr := activeNote(ctx, app, input.NoteID)
	if appErr != nil {
		return nil, appErr
	}
	if note.Published == nil || note.Published.GistID == "" {
		return nil, apperrors.NewApplicationError(mappings.PublishNotPublishedError, nil)
	}
	if err := app.Integrations.GitHub.DeleteGist(ctx, token, note.Published.GistID); err != nil && !github.IsNotFound(err) {
		return nil, githubError(err)
	}
	if appErr := setPublished(ctx, app, input.NoteID, nil); appErr != nil {
		return nil, appErr
	}
	note.Published = nil
	return &UnpublishOutput{Data: toNoteOutputData(*note)}, nil
}
