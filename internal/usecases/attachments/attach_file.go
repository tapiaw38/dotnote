package attachments

import (
	"context"

	attachmentsRepo "dotnote/internal/adapters/datasources/attachments"
	"errors"
	"path/filepath"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

//go:generate mockgen -source=attach_file.go -destination=mocks/attach_file_mock.go -package=mocks

type (
	AttachFileUsecase interface {
		Execute(context.Context, AttachFileInput) (*AttachFileOutput, apperrors.ApplicationError)
	}

	attachFileUsecase struct {
		contextFactory appcontext.Factory
	}

	AttachFileInput struct {
		Path string
	}

	AttachFileOutput struct {
		Data string `json:"data"`
	}
)

func NewAttachFileUsecase(contextFactory appcontext.Factory) AttachFileUsecase {
	return &attachFileUsecase{contextFactory: contextFactory}
}

func (u *attachFileUsecase) Execute(ctx context.Context, input AttachFileInput) (*AttachFileOutput, apperrors.ApplicationError) {
	app := u.contextFactory()
	data, err := app.Repositories.Attachments.ReadSource(input.Path)
	if errors.Is(err, attachmentsRepo.ErrInvalidSource) {
		return nil, apperrors.NewApplicationError(mappings.AttachmentFileInvalidError, err)
	}
	if err != nil {
		return nil, apperrors.NewApplicationError(mappings.AttachmentFileReadError, err)
	}
	reference, appErr := addAttachment(app, filepath.Base(input.Path), data)
	if appErr != nil {
		return nil, appErr
	}
	return &AttachFileOutput{Data: reference}, nil
}
