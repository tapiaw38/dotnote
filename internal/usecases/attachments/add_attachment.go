package attachments

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
)

//go:generate mockgen -source=add_attachment.go -destination=mocks/add_attachment_mock.go -package=mocks

type (
	AddAttachmentUsecase interface {
		Execute(context.Context, AddAttachmentInput) (*AddAttachmentOutput, apperrors.ApplicationError)
	}

	addAttachmentUsecase struct {
		contextFactory appcontext.Factory
	}

	AddAttachmentInput struct {
		Name    string
		Content []byte
	}

	AddAttachmentOutput struct {
		Data string `json:"data"`
	}
)

func NewAddAttachmentUsecase(contextFactory appcontext.Factory) AddAttachmentUsecase {
	return &addAttachmentUsecase{contextFactory: contextFactory}
}

func (u *addAttachmentUsecase) Execute(ctx context.Context, input AddAttachmentInput) (*AddAttachmentOutput, apperrors.ApplicationError) {
	reference, err := addAttachment(u.contextFactory(), input.Name, input.Content)
	if err != nil {
		return nil, err
	}
	return &AddAttachmentOutput{Data: reference}, nil
}
