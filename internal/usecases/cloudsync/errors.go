package cloudsync

import (
	"errors"

	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"dotnote/internal/usecases/cloudsync/engine"
)

func mapError(err error) apperrors.ApplicationError {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, engine.ErrSession):
		return apperrors.NewApplicationError(mappings.SyncAccessDeniedError, err)
	case errors.Is(err, engine.ErrQuota):
		return apperrors.NewApplicationError(mappings.SyncQuotaExceededError, err)
	case errors.Is(err, engine.ErrPlan):
		return apperrors.NewApplicationError(mappings.SyncEntitlementError, err)
	case errors.Is(err, engine.ErrFreeEnded):
		return apperrors.NewApplicationError(mappings.SyncFreeMonthEndedError, err)
	case errors.Is(err, engine.ErrLibraryExists):
		return apperrors.NewApplicationError(mappings.SyncLibraryExistsError, err)
	case errors.Is(err, errRecovery):
		return apperrors.NewApplicationError(mappings.SyncRecoveryInvalidError, err)
	case errors.Is(err, errSetup):
		return apperrors.NewApplicationError(mappings.SyncSetupError, err)
	default:
		return apperrors.Wrap(mappings.UnexpectedError, err)
	}
}

var (
	errRecovery = errors.New("invalid recovery code")
	errSetup    = errors.New("sync setup is not ready")
)
