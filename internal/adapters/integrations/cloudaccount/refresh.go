package cloudaccount

import (
	"context"
	"errors"
	"time"

	"dotnote/internal/adapters/integrations/authapi"
	"dotnote/internal/adapters/integrations/coreapi"
	"dotnote/internal/domain"
)

func (s *session) AccessToken(ctx context.Context) (string, error) {
	return s.token(ctx, false)
}

func (s *session) RefreshAccessToken(ctx context.Context, rejected string) (string, error) {
	s.refreshMu.Lock()
	defer s.refreshMu.Unlock()
	s.mu.Lock()
	current := s.access
	s.mu.Unlock()
	if current != "" && current != rejected {
		return current, nil
	}
	return s.rotate(ctx)
}

func (s *session) token(ctx context.Context, force bool) (string, error) {
	s.mu.Lock()
	access, expires := s.access, s.expires
	s.mu.Unlock()
	if !force && access != "" && time.Until(expires) > time.Minute {
		return access, nil
	}
	s.refreshMu.Lock()
	defer s.refreshMu.Unlock()
	s.mu.Lock()
	access, expires = s.access, s.expires
	s.mu.Unlock()
	if !force && access != "" && time.Until(expires) > time.Minute {
		return access, nil
	}
	return s.rotate(ctx)
}

const refreshLimit = 20 * time.Second

func (s *session) rotate(ctx context.Context) (string, error) {
	refreshCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), refreshLimit)
	defer cancel()
	endpoints := s.Endpoints()
	if !endpoints.Valid() || endpoints.AuthURL == "" {
		return "", ErrSettings
	}
	refresh, err := s.secrets.Get(refreshSecret)
	if secretUnavailable(err) {
		return "", ErrKeyring
	}
	if err != nil || refresh == "" {
		_ = s.clearMemory()
		return "", ErrSignedOut
	}
	tokens, identity, err := s.auth.Refresh(refreshCtx, endpoints.AuthURL, refresh)
	if err != nil {
		if errors.Is(err, authapi.ErrSessionRejected) {
			_ = s.dropSession()
			return "", ErrSessionEnded
		}
		return "", err
	}
	if err := s.store(tokens, identity); err != nil {
		return "", err
	}
	return tokens.Access, nil
}

func (s *session) clearMemory() error {
	s.mu.Lock()
	s.access = ""
	s.expires = time.Time{}
	s.identity = domain.AccountIdentity{}
	s.mu.Unlock()
	return nil
}

func (s *session) Account(ctx context.Context) (domain.CloudAccount, error) {
	endpoints := s.Endpoints()
	token, err := s.AccessToken(ctx)
	if err != nil {
		return domain.CloudAccount{}, err
	}
	account, err := s.loadAccount(ctx, endpoints, token)
	if errors.Is(err, coreapi.ErrUnauthorized) {
		token, err = s.token(ctx, true)
		if err != nil {
			return domain.CloudAccount{}, err
		}
		account, err = s.loadAccount(ctx, endpoints, token)
	}
	return account, err
}
