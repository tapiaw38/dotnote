package cloud

import (
	"context"
	"errors"
	"io"
	"net/http"

	"dotnote/internal/adapters/integrations/cloudaccount"
	"dotnote/internal/adapters/integrations/coreapi"
	"dotnote/internal/domain"
)

const maxObject = 32 << 20

func (s *Store) presign(ctx context.Context, input coreapi.PresignRequest) (coreapi.Presign, error) {
	if !domain.ValidRemoteKey(input.ObjectKey) {
		return coreapi.Presign{}, ErrInvalidKey
	}
	token, err := s.session.AccessToken(ctx)
	if err != nil {
		if errors.Is(err, cloudaccount.ErrSignedOut) {
			return coreapi.Presign{}, ErrSignedOut
		}
		return coreapi.Presign{}, err
	}
	signed, err := s.core.Presign(ctx, s.session.Endpoints().CoreURL, token, input)
	if err != nil {
		return coreapi.Presign{}, mapCore(err)
	}
	if !domain.ValidTransferURL(signed.URL) {
		return coreapi.Presign{}, ErrUnreachable
	}
	return signed, nil
}

func (s *Store) transfer(ctx context.Context, signed coreapi.Presign, body io.Reader, out *[]byte) error {
	request, err := http.NewRequestWithContext(ctx, signed.Method, signed.URL, body)
	if err != nil {
		return ErrUnreachable
	}
	for name, value := range signed.Headers {
		request.Header.Set(name, value)
	}
	response, err := s.http.Do(request)
	if err != nil {
		return ErrUnreachable
	}
	defer response.Body.Close()
	data, err := io.ReadAll(io.LimitReader(response.Body, maxObject+1))
	if err != nil || len(data) > maxObject {
		return ErrUnreachable
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return ErrUnreachable
	}
	if out != nil {
		*out = data
	}
	return nil
}

func mapCore(err error) error {
	switch {
	case errors.Is(err, coreapi.ErrQuota):
		return ErrQuota
	case errors.Is(err, coreapi.ErrForbidden):
		return ErrEntitlement
	case errors.Is(err, coreapi.ErrUnauthorized):
		return ErrSignedOut
	case errors.Is(err, coreapi.ErrInvalid):
		return ErrInvalidKey
	default:
		return ErrUnreachable
	}
}
