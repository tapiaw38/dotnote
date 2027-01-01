package cloudsync

import (
	"context"
	"encoding/base64"

	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/synccrypto"
	"dotnote/internal/usecases/cloudsync/engine"
)

type (
	JoinSyncUsecase interface {
		Execute(context.Context, JoinSyncInput) (*JoinSyncOutput, apperrors.ApplicationError)
	}
	joinSyncUsecase struct{ service *Service }
	JoinSyncInput   struct{ Code string }
	JoinSyncOutput  struct {
		Data StatusOutputData `json:"data"`
	}
)

func NewJoinSyncUsecase(service *Service) JoinSyncUsecase {
	return &joinSyncUsecase{service: service}
}

func (u *joinSyncUsecase) Execute(ctx context.Context, input JoinSyncInput) (*JoinSyncOutput, apperrors.ApplicationError) {
	if err := u.service.join(ctx, input.Code); err != nil {
		return nil, mapError(err)
	}
	status, err := u.service.Status(ctx)
	if err != nil {
		return nil, mapError(err)
	}
	return &JoinSyncOutput{Data: statusData(status)}, nil
}

func (s *Service) join(ctx context.Context, raw string) error {
	code, err := synccrypto.ParseRecoveryCode(raw)
	if err != nil {
		return errRecovery
	}
	userID, err := s.user(ctx)
	if err != nil {
		return err
	}
	remote, err := s.client.GetLibrary(ctx)
	if err != nil {
		return err
	}
	if remote == nil {
		return engine.ErrLibraryMissing
	}
	salt, err := base64.StdEncoding.DecodeString(remote.RecoverySalt)
	if err != nil {
		return errRecovery
	}
	wrapped, err := base64.StdEncoding.DecodeString(remote.WrappedKey)
	if err != nil {
		return errRecovery
	}
	key, err := synccrypto.Unwrap(code, salt, wrapped, synccrypto.RecoveryAAD{UserID: userID, LibraryID: remote.LibraryID, KeyID: remote.KeyID})
	if err != nil {
		return errRecovery
	}
	if err := s.secrets.SaveLibraryKey(key); err != nil {
		return engine.ErrKeyring
	}
	if err := s.secrets.SaveRecoveryCode(code); err != nil {
		return engine.ErrKeyring
	}
	if err := s.store.EnableSync(ctx, userID, remote.LibraryID); err != nil {
		return err
	}
	s.runner.Start()
	s.runner.NotifySession()
	return nil
}
