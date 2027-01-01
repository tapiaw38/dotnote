package cloudsync

import (
	"context"

	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/synccrypto"
	"dotnote/internal/usecases/cloudsync/engine"
)

type (
	ShowSyncRecoveryCodeUsecase interface {
		Execute(context.Context, ShowSyncRecoveryCodeInput) (*ShowSyncRecoveryCodeOutput, apperrors.ApplicationError)
	}
	showSyncRecoveryCodeUsecase struct{ service *Service }
	ShowSyncRecoveryCodeInput   struct{}
	ShowSyncRecoveryCodeOutput  struct {
		Data CodeOutputData `json:"data"`
	}
)

func NewShowSyncRecoveryCodeUsecase(service *Service) ShowSyncRecoveryCodeUsecase {
	return &showSyncRecoveryCodeUsecase{service: service}
}

func (u *showSyncRecoveryCodeUsecase) Execute(context.Context, ShowSyncRecoveryCodeInput) (*ShowSyncRecoveryCodeOutput, apperrors.ApplicationError) {
	code, err := u.service.secrets.LoadRecoveryCode()
	if err != nil {
		return nil, mapError(engine.ErrKeyring)
	}
	return &ShowSyncRecoveryCodeOutput{Data: CodeOutputData{RecoveryCode: synccrypto.FormatRecoveryCode(code)}}, nil
}
