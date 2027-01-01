package cloudsync

import (
	"context"

	apperrors "dotnote/internal/platform/errors"
)

type (
	DeleteCloudCopyUsecase interface {
		Execute(context.Context, DeleteCloudCopyInput) (*DeleteCloudCopyOutput, apperrors.ApplicationError)
	}
	deleteCloudCopyUsecase struct{ service *Service }
	DeleteCloudCopyInput   struct{}
	DeleteCloudCopyOutput  struct {
		Data StatusOutputData `json:"data"`
	}
)

func NewDeleteCloudCopyUsecase(service *Service) DeleteCloudCopyUsecase {
	return &deleteCloudCopyUsecase{service: service}
}

func (u *deleteCloudCopyUsecase) Execute(ctx context.Context, _ DeleteCloudCopyInput) (*DeleteCloudCopyOutput, apperrors.ApplicationError) {
	if err := u.service.deleteCloud(ctx); err != nil {
		return nil, mapError(err)
	}
	status, err := u.service.Status(ctx)
	if err != nil {
		return nil, mapError(err)
	}
	return &DeleteCloudCopyOutput{Data: statusData(status)}, nil
}

func (s *Service) deleteCloud(ctx context.Context) error {
	return s.engine.Hold(func() error { return s.deleteCloudLocked(ctx) })
}

func (s *Service) deleteCloudLocked(ctx context.Context) error {
	state, err := s.store.SyncState(ctx)
	if err != nil {
		return err
	}
	libraryID := state.LibraryID
	if libraryID == "" {
		remote, err := s.client.GetLibrary(ctx)
		if err != nil {
			return err
		}
		if remote == nil {
			return s.finishDelete(ctx)
		}
		libraryID = remote.LibraryID
	}
	if err := s.client.DeleteLibrary(ctx, libraryID); err != nil {
		return err
	}
	return s.finishDelete(ctx)
}

func (s *Service) finishDelete(ctx context.Context) error {
	if err := s.store.DisableSync(ctx); err != nil {
		return err
	}
	_ = s.secrets.DeleteLibraryKey()
	_ = s.secrets.DeleteRecoveryCode()
	return nil
}
