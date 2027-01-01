package cloudsync

import (
	"context"

	apperrors "dotnote/internal/platform/errors"
)

type (
	CancelSyncSetupUsecase interface {
		Execute(context.Context, CancelSyncSetupInput) (*CancelSyncSetupOutput, apperrors.ApplicationError)
	}
	cancelSyncSetupUsecase struct{ service *Service }
	CancelSyncSetupInput   struct{}
	CancelSyncSetupOutput  struct {
		Data StatusOutputData `json:"data"`
	}
)

func NewCancelSyncSetupUsecase(service *Service) CancelSyncSetupUsecase {
	return &cancelSyncSetupUsecase{service: service}
}

func (u *cancelSyncSetupUsecase) Execute(ctx context.Context, _ CancelSyncSetupInput) (*CancelSyncSetupOutput, apperrors.ApplicationError) {
	u.service.mu.Lock()
	u.service.setup = nil
	u.service.mu.Unlock()
	status, err := u.service.Status(ctx)
	if err != nil {
		return nil, mapError(err)
	}
	return &CancelSyncSetupOutput{Data: statusData(status)}, nil
}
