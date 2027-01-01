package account

import (
	"errors"

	"dotnote/internal/adapters/integrations/authapi"
	"dotnote/internal/adapters/integrations/cloudaccount"
	"dotnote/internal/adapters/integrations/coreapi"
	"dotnote/internal/adapters/integrations/syncremote/cloud"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

func mapError(err error) apperrors.ApplicationError {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, authapi.ErrDeviceExpired):
		return apperrors.NewApplicationError(mappings.AccountDeviceExpiredError, err)
	case errors.Is(err, authapi.ErrDeviceUnknown), errors.Is(err, cloudaccount.ErrDeviceIdle):
		return apperrors.NewApplicationError(mappings.AccountDeviceMissingError, err)
	case errors.Is(err, authapi.ErrInvalidResponse), errors.Is(err, coreapi.ErrInvalid):
		return apperrors.NewApplicationError(mappings.AccountResponseInvalidError, err)
	case errors.Is(err, cloudaccount.ErrSessionEnded):
		return apperrors.NewApplicationError(mappings.AccountSignedOutError, err)
	case errors.Is(err, cloudaccount.ErrSignedOut), errors.Is(err, cloud.ErrSignedOut), errors.Is(err, coreapi.ErrUnauthorized), errors.Is(err, authapi.ErrSessionRejected):
		return apperrors.NewApplicationError(mappings.AccountSessionRequiredError, err)
	case errors.Is(err, cloudaccount.ErrKeyring):
		return apperrors.NewApplicationError(mappings.AccountKeyringLockedError, err)
	case errors.Is(err, cloudaccount.ErrSettings):
		return apperrors.NewApplicationError(mappings.AccountSettingsInvalidError, err)
	case errors.Is(err, cloud.ErrQuota):
		return apperrors.NewApplicationError(mappings.SyncQuotaExceededError, err)
	case errors.Is(err, cloud.ErrEntitlement):
		return apperrors.NewApplicationError(mappings.SyncEntitlementError, err)
	case errors.Is(err, cloud.ErrInvalidKey):
		return apperrors.NewApplicationError(mappings.SyncObjectInvalidError, err)
	default:
		return apperrors.NewApplicationError(mappings.AccountServiceUnreachableError, err)
	}
}
