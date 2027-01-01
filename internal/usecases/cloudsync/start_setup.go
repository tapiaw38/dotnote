package cloudsync

import (
	"context"

	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/synccrypto"
)

type (
	StartSyncSetupUsecase interface {
		Execute(context.Context, StartSyncSetupInput) (*StartSyncSetupOutput, apperrors.ApplicationError)
	}
	startSyncSetupUsecase struct{ service *Service }
	StartSyncSetupInput   struct{}
	StartSyncSetupOutput  struct {
		Data SetupOutputData `json:"data"`
	}
)

func NewStartSyncSetupUsecase(service *Service) StartSyncSetupUsecase {
	return &startSyncSetupUsecase{service: service}
}

func (u *startSyncSetupUsecase) Execute(ctx context.Context, _ StartSyncSetupInput) (*StartSyncSetupOutput, apperrors.ApplicationError) {
	data, err := u.service.startSetup(ctx)
	if err != nil {
		return nil, mapError(err)
	}
	return &StartSyncSetupOutput{Data: data}, nil
}

func (s *Service) startSetup(ctx context.Context) (SetupOutputData, error) {
	if _, err := s.user(ctx); err != nil {
		return SetupOutputData{}, err
	}
	remote, err := s.client.GetLibrary(ctx)
	if err != nil {
		return SetupOutputData{}, err
	}
	if remote != nil {
		if key, keyErr := s.secrets.LoadLibraryKey(); keyErr == nil && key.KeyID() == remote.KeyID {
			return SetupOutputData{Mode: "resume"}, nil
		}
		return SetupOutputData{Mode: "join"}, nil
	}
	key, err := synccrypto.GenerateLibraryKey()
	if err != nil {
		return SetupOutputData{}, err
	}
	code, err := synccrypto.GenerateRecoveryCode()
	if err != nil {
		return SetupOutputData{}, err
	}
	s.mu.Lock()
	s.setup = &setupSecret{key: key, code: code, id: newLibraryID()}
	s.mu.Unlock()
	return SetupOutputData{Mode: "new", RecoveryCode: synccrypto.FormatRecoveryCode(code)}, nil
}
