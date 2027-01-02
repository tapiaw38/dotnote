package attachments

import (
	"context"
	"errors"
	"os"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

//go:generate mockgen -source=save_attachment.go -destination=mocks/save_attachment_mock.go -package=mocks

type (
	SaveAttachmentUsecase interface {
		Execute(context.Context, SaveAttachmentInput) (*SaveAttachmentOutput, apperrors.ApplicationError)
	}

	saveAttachmentUsecase struct {
		contextFactory appcontext.Factory
	}

	SaveAttachmentInput struct {
		URI        string
		Name       string
		ChoosePath func(defaultName string) (string, error)
	}

	SaveAttachmentOutput struct {
		Data bool `json:"data"`
	}
)

func NewSaveAttachmentUsecase(contextFactory appcontext.Factory) SaveAttachmentUsecase {
	return &saveAttachmentUsecase{contextFactory: contextFactory}
}

func (u *saveAttachmentUsecase) Execute(ctx context.Context, input SaveAttachmentInput) (*SaveAttachmentOutput, apperrors.ApplicationError) {
	app := u.contextFactory()
	id := parseAttachmentURI(input.URI)
	if id == "" {
		return nil, apperrors.NewApplicationError(mappings.AttachmentLinkInvalidError, nil)
	}
	real, aliased, err := resolveSaved(app, id)
	if err != nil {
		return nil, apperrors.NewApplicationError(mappings.AttachmentGetQueryError, err)
	}
	data, err := app.Repositories.Attachments.Read(real)
	if errors.Is(err, os.ErrNotExist) {
		return nil, apperrors.NewApplicationError(mappings.AttachmentGetNotFoundError, err)
	}
	if err != nil {
		return nil, apperrors.NewApplicationError(mappings.AttachmentGetQueryError, err)
	}
	defaultName := safeAttachmentName(input.Name)
	if defaultName == "" {
		defaultName = real
	} else if aliased {
		defaultName = replaceExtension(defaultName, real)
	}
	path, err := input.ChoosePath(defaultName)
	if err != nil {
		return nil, apperrors.Wrap(mappings.AttachmentSaveError, err)
	}
	if path == "" {
		return &SaveAttachmentOutput{}, nil
	}
	if app.OwnsLibraryFile(path) {
		return nil, apperrors.NewApplicationError(mappings.ExportLiveLibraryError, nil)
	}
	if err := app.Repositories.Attachments.WriteCopy(path, data); err != nil {
		return nil, apperrors.NewApplicationError(mappings.AttachmentSaveError, err)
	}
	return &SaveAttachmentOutput{Data: true}, nil
}
