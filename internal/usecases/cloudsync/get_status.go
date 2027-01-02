package cloudsync

import (
	"context"

	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

type (
	GetSyncStatusUsecase interface {
		Execute(context.Context, GetSyncStatusInput) (*GetSyncStatusOutput, apperrors.ApplicationError)
	}
	getSyncStatusUsecase struct{ service *Service }
	GetSyncStatusInput   struct{}
	GetSyncStatusOutput  struct {
		Data StatusOutputData `json:"data"`
	}
)

func NewGetSyncStatusUsecase(service *Service) GetSyncStatusUsecase {
	return &getSyncStatusUsecase{service: service}
}

func (u *getSyncStatusUsecase) Execute(ctx context.Context, _ GetSyncStatusInput) (*GetSyncStatusOutput, apperrors.ApplicationError) {
	status, err := u.service.Status(ctx)
	if err != nil {
		return nil, apperrors.Wrap(mappings.UnexpectedError, err)
	}
	return &GetSyncStatusOutput{Data: statusData(status)}, nil
}
