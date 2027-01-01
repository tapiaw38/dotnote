package cloudsync

import (
	"context"

	apperrors "dotnote/internal/platform/errors"
)

type (
	DisableSyncUsecase interface {
		Execute(context.Context, DisableSyncInput) (*DisableSyncOutput, apperrors.ApplicationError)
	}
	disableSyncUsecase struct{ service *Service }
	DisableSyncInput   struct{}
	DisableSyncOutput  struct {
		Data StatusOutputData `json:"data"`
	}
)

func NewDisableSyncUsecase(service *Service) DisableSyncUsecase {
	return &disableSyncUsecase{service: service}
}

func (u *disableSyncUsecase) Execute(ctx context.Context, _ DisableSyncInput) (*DisableSyncOutput, apperrors.ApplicationError) {
	if err := u.service.engine.Hold(func() error { return u.service.store.DisableSync(ctx) }); err != nil {
		return nil, mapError(err)
	}
	status, err := u.service.Status(ctx)
	if err != nil {
		return nil, mapError(err)
	}
	return &DisableSyncOutput{Data: statusData(status)}, nil
}
