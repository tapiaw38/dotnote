package cloudaccount

import (
	"context"
	"errors"

	"dotnote/internal/adapters/integrations/coreapi"
	"dotnote/internal/domain"
)

func (s *session) loadAccount(ctx context.Context, endpoints domain.CloudEndpoints, token string) (domain.CloudAccount, error) {
	identity, _ := s.Current()
	if identity.ID == "" && identity.Email == "" {
		me, err := s.auth.Me(ctx, endpoints.AuthURL, token)
		if err != nil {
			return domain.CloudAccount{}, err
		}
		identity = me
		s.mu.Lock()
		s.identity = me
		s.mu.Unlock()
	}
	if err := s.ensureProfile(ctx, endpoints, token, identity); err != nil {
		return domain.CloudAccount{}, err
	}
	account, err := s.core.GetAccount(ctx, endpoints.CoreURL, token)
	if err != nil {
		return domain.CloudAccount{}, err
	}
	account.Identity = identity
	account.SignedIn = true
	return account, nil
}

func SignedOut(err error) bool {
	return errors.Is(err, ErrSignedOut) || errors.Is(err, coreapi.ErrUnauthorized)
}
