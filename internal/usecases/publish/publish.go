package publish

import (
	"context"
	"strings"

	"dotnote/internal/adapters/integrations/github"
	"dotnote/internal/usecases/library"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

//go:generate mockgen -source=publish.go -destination=mocks/publish_mock.go -package=mocks

type (
	PublishUsecase interface {
		Execute(context.Context, PublishInput) (*PublishOutput, apperrors.ApplicationError)
	}

	publishUsecase struct {
		contextFactory appcontext.Factory
	}

	PublishInput struct {
		NoteID string
		HTML   string
	}

	PublishOutput struct {
		Data library.NoteOutputData `json:"data"`
	}
)

func NewPublishUsecase(contextFactory appcontext.Factory) PublishUsecase {
	return &publishUsecase{contextFactory: contextFactory}
}

func (u *publishUsecase) Execute(ctx context.Context, input PublishInput) (*PublishOutput, apperrors.ApplicationError) {
	app := u.contextFactory()
	token, appErr := connectedToken(app)
	if appErr != nil {
		return nil, appErr
	}
	note, appErr := activeNote(ctx, app, input.NoteID)
	if appErr != nil {
		return nil, appErr
	}
	if strings.TrimSpace(input.HTML) == "" {
		return nil, apperrors.NewApplicationError(mappings.PublishEmptyError, nil)
	}
	if len(input.HTML) > maxHTMLBytes {
		return nil, apperrors.NewApplicationError(mappings.PublishTooLargeError, nil)
	}
	published, appErr := upload(ctx, app, token, *note, github.Gist{Description: note.Title, Files: map[string]string{htmlFile: input.HTML, markdownFile: note.Body}})
	if appErr != nil {
		return nil, appErr
	}
	if published.GistID == "" {
		return nil, apperrors.NewApplicationError(mappings.PublishNoIDError, nil)
	}
	published.UpdatedAt = float64(app.Config.Now().UnixMilli())
	if appErr := setPublished(ctx, app, input.NoteID, &published); appErr != nil {
		return nil, appErr
	}
	note.Published = &published
	return &PublishOutput{Data: toNoteOutputData(*note)}, nil
}
