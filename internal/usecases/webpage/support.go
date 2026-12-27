package webpage

import (
	"errors"

	"dotnote/internal/adapters/integrations/webpage"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

func requestError(err error, notFound mappings.ErrorDetails) apperrors.ApplicationError {
	for _, known := range []struct {
		cause   error
		details mappings.ErrorDetails
	}{
		{webpage.ErrInvalidAddress, mappings.WebPageAddressInvalidError},
		{webpage.ErrBlockedAddress, mappings.WebPageAddressBlockedError},
		{webpage.ErrNotFound, notFound},
		{webpage.ErrTooLarge, mappings.WebPageFileTooLargeError},
		{webpage.ErrUnreachable, mappings.WebPageUnreachableError},
	} {
		if errors.Is(err, known.cause) {
			return apperrors.NewApplicationError(known.details, known.cause)
		}
	}
	return apperrors.NewApplicationError(mappings.WebPageUnreachableError, nil)
}
