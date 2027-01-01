package engine

import (
	"dotnote/internal/adapters/integrations/aiprovider"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"errors"
	"fmt"
)

var providerErrors = []struct {
	cause   error
	details mappings.ErrorDetails
}{
	{aiprovider.ErrUnreachable, mappings.AIUnreachableError},
	{aiprovider.ErrTimeout, mappings.AITimeoutError},
	{aiprovider.ErrAccessRejected, mappings.AIAccessRejectedError},
	{aiprovider.ErrRateLimited, mappings.AIRateLimitError},
	{aiprovider.ErrModelRejected, mappings.AIModelRejectedError},
	{aiprovider.ErrOversized, mappings.AIResponseSizeError},
	{aiprovider.ErrInvalidResponse, mappings.AIResponseInvalidError},
	{aiprovider.ErrNoText, mappings.AINoTextError},
	{aiprovider.ErrTextTooLarge, mappings.AITextTooLargeError},
	{aiprovider.ErrUsageLimit, mappings.AIUsageLimitError},
	{aiprovider.ErrFreeUsageLimit, mappings.AIFreeUsageLimitError},
	{aiprovider.ErrAccountNeeded, mappings.AIAccountNeededError},
	{aiprovider.ErrEntitlement, mappings.AIEntitlementError},
	{aiprovider.ErrFreeMonthEnded, mappings.AIFreeMonthEndedError},
}

func providerError(err error) error {
	for _, known := range providerErrors {
		if errors.Is(err, known.cause) {
			return apperrors.NewApplicationError(known.details, err)
		}
	}
	var status *aiprovider.StatusError
	if errors.As(err, &status) {
		return apperrors.NewApplicationError(mappings.AIStatusError, err).WithMessage(fmt.Sprintf("The provider returned HTTP %d.", status.Status))
	}
	return apperrors.Wrap(mappings.AIUnexpectedError, err)
}
