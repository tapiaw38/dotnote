package cloudsync

import (
	"context"

	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/usecases/cloudsync/engine"
)

type (
	ResumeSyncUsecase interface {
		Execute(context.Context, ResumeSyncInput) (*ResumeSyncOutput, apperrors.ApplicationError)
	}
	resumeSyncUsecase struct{ service *Service }
	ResumeSyncInput   struct{}
	ResumeSyncOutput  struct {
		Data StatusOutputData `json:"data"`
	}
)

func NewResumeSyncUsecase(service *Service) ResumeSyncUsecase {
	return &resumeSyncUsecase{service: service}
}

func (u *resumeSyncUsecase) Execute(ctx context.Context, _ ResumeSyncInput) (*ResumeSyncOutput, apperrors.ApplicationError) {
	if err := u.service.resume(ctx); err != nil {
		return nil, mapError(err)
	}
	status, err := u.service.Status(ctx)
	if err != nil {
		return nil, mapError(err)
	}
	return &ResumeSyncOutput{Data: statusData(status)}, nil
}

func (s *Service) resume(ctx context.Context) error {
	userID, err := s.user(ctx)
	if err != nil {
		return err
	}
	key, err := s.secrets.LoadLibraryKey()
	if err != nil {
		return engine.ErrKeyring
	}
	remote, err := s.client.GetLibrary(ctx)
	if err != nil {
		return err
	}
	if remote == nil {
		return engine.ErrLibraryMissing
	}
	if remote.KeyID != key.KeyID() {
		return engine.ErrKey
	}
	state, err := s.store.SyncState(ctx)
	if err != nil {
		return err
	}
	if !state.Enabled || state.LibraryID != remote.LibraryID || state.UserID != userID {
		if err := s.store.EnableSync(ctx, userID, remote.LibraryID); err != nil {
			return err
		}
	}
	s.runner.Start()
	s.runner.NotifySession()
	return nil
}
