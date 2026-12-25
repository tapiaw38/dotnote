package capture

import (
	"context"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

//go:generate mockgen -source=get_capture_context.go -destination=mocks/get_capture_context_mock.go -package=mocks

type (
	GetCaptureContextUsecase interface {
		Execute(context.Context, GetCaptureContextInput) (*GetCaptureContextOutput, apperrors.ApplicationError)
	}

	getCaptureContextUsecase struct {
		contextFactory appcontext.Factory
	}

	GetCaptureContextInput struct{}

	GetCaptureContextOutput struct {
		Data ContextOutputData `json:"data"`
	}
)

func NewGetCaptureContextUsecase(contextFactory appcontext.Factory) GetCaptureContextUsecase {
	return &getCaptureContextUsecase{contextFactory: contextFactory}
}

func (u *getCaptureContextUsecase) Execute(ctx context.Context, input GetCaptureContextInput) (*GetCaptureContextOutput, apperrors.ApplicationError) {
	notebookID, err := u.contextFactory().Integrations.Capture.Context(ctx)
	if err != nil {
		return nil, apperrors.Wrap(mappings.CaptureUnavailableError, err)
	}
	return &GetCaptureContextOutput{Data: ContextOutputData{NotebookID: notebookID}}, nil
}
