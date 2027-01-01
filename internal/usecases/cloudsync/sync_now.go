package cloudsync

import (
	"context"

	apperrors "dotnote/internal/platform/errors"
)

type (
	SyncNowUsecase interface {
		Execute(context.Context, SyncNowInput) (*SyncNowOutput, apperrors.ApplicationError)
	}
	syncNowUsecase struct{ service *Service }
	SyncNowInput   struct{}
	SyncNowOutput  struct {
		Data StatusOutputData `json:"data"`
	}
)

func NewSyncNowUsecase(service *Service) SyncNowUsecase {
	return &syncNowUsecase{service: service}
}

func (u *syncNowUsecase) Execute(ctx context.Context, _ SyncNowInput) (*SyncNowOutput, apperrors.ApplicationError) {
	if err := u.service.runner.SyncNow(ctx); err != nil {
		status, statusErr := u.service.Status(ctx)
		if statusErr != nil {
			return nil, mapError(statusErr)
		}
		if status.Phase == "paused" || status.Phase == "retrying" {
			return &SyncNowOutput{Data: statusData(status)}, nil
		}
		return nil, mapError(err)
	}
	status, err := u.service.Status(ctx)
	if err != nil {
		return nil, mapError(err)
	}
	return &SyncNowOutput{Data: statusData(status)}, nil
}
