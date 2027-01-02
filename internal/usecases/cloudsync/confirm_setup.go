package cloudsync

import (
	"context"
	"errors"
	"strings"
	"unicode"

	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/synccrypto"
	"dotnote/internal/usecases/cloudsync/engine"
)

type (
	ConfirmSyncSetupUsecase interface {
		Execute(context.Context, ConfirmSyncSetupInput) (*ConfirmSyncSetupOutput, apperrors.ApplicationError)
	}
	confirmSyncSetupUsecase struct{ service *Service }
	ConfirmSyncSetupInput   struct{ LastGroup string }
	ConfirmSyncSetupOutput  struct {
		Data StatusOutputData `json:"data"`
	}
)

func NewConfirmSyncSetupUsecase(service *Service) ConfirmSyncSetupUsecase {
	return &confirmSyncSetupUsecase{service: service}
}

func (u *confirmSyncSetupUsecase) Execute(ctx context.Context, input ConfirmSyncSetupInput) (*ConfirmSyncSetupOutput, apperrors.ApplicationError) {
	if err := u.service.confirmSetup(ctx, input.LastGroup); err != nil {
		return nil, mapError(err)
	}
	status, err := u.service.Status(ctx)
	if err != nil {
		return nil, mapError(err)
	}
	return &ConfirmSyncSetupOutput{Data: statusData(status)}, nil
}

func (s *Service) confirmSetup(ctx context.Context, lastGroup string) error {
	userID, err := s.user(ctx)
	if err != nil {
		return err
	}
	s.mu.Lock()
	setup := s.setup
	s.mu.Unlock()
	if setup == nil {
		return errSetup
	}
	if !sameConfirmationGroup(synccrypto.RecoveryConfirmationGroup(setup.code), lastGroup) {
		return errRecovery
	}
	if err := s.secrets.SaveLibraryKey(setup.key); err != nil {
		return engine.ErrKeyring
	}
	if err := s.secrets.SaveRecoveryCode(setup.code); err != nil {
		return engine.ErrKeyring
	}
	if err := s.createOrAdopt(ctx, userID, setup); err != nil {
		return err
	}
	if err := s.store.EnableSync(ctx, userID, setup.id); err != nil {
		return err
	}
	s.mu.Lock()
	s.setup = nil
	s.mu.Unlock()
	s.runner.Start()
	s.runner.NotifySession()
	return nil
}

func sameConfirmationGroup(expected, input string) bool {
	var normalized strings.Builder
	for _, r := range input {
		if r == '-' || unicode.IsSpace(r) {
			continue
		}
		r = unicode.ToUpper(r)
		switch r {
		case 'O':
			r = '0'
		case 'I', 'L':
			r = '1'
		}
		normalized.WriteRune(r)
	}
	return normalized.String() == expected
}

func (s *Service) createOrAdopt(ctx context.Context, userID string, setup *setupSecret) error {
	salt, wrapped, err := wrapKey(setup.key, setup.code, userID, setup.id)
	if err != nil {
		return err
	}
	_, err = s.client.CreateLibrary(ctx, engine.RemoteLibrary{LibraryID: setup.id, KeyID: setup.key.KeyID(), RecoverySalt: salt, WrappedKey: wrapped})
	if err == nil {
		return nil
	}
	if !errors.Is(err, engine.ErrLibraryExists) {
		return err
	}
	remote, getErr := s.client.GetLibrary(ctx)
	if getErr != nil {
		return getErr
	}
	if remote == nil || remote.LibraryID != setup.id || remote.KeyID != setup.key.KeyID() {
		return engine.ErrLibraryExists
	}
	return nil
}

func statusData(status engine.Status) StatusOutputData {
	return StatusOutputData{CompressImages: status.CompressImages, Phase: status.Phase, Reason: status.Reason, LastSyncedAt: status.LastSyncedAt, Pending: status.Pending, Conflicts: status.Conflicts, Skipped: status.Skipped}
}
