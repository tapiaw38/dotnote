package engine

import (
	"context"

	"dotnote/internal/adapters/integrations/aiprovider"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

func (s *Service) requestCredential(id string) (*Provider, string, error) {
	s.mu.Lock()
	p := s.provider(id)
	if p == nil || !p.Configured {
		s.mu.Unlock()
		return nil, "", apperrors.NewApplicationError(mappings.AINotConfiguredError, nil)
	}
	copy := *p
	account := s.account
	s.mu.Unlock()
	if copy.ID == "dotnote" || copy.Auth == "account" {
		return s.accountCredential(copy, account)
	}
	key, err := s.secrets.Get(id)
	if err != nil || !validKey(key) {
		return nil, "", apperrors.NewApplicationError(mappings.AIKeyUnreadableError, nil)
	}
	return &copy, key, nil
}

func (s *Service) accountCredential(provider Provider, account AccountSession) (*Provider, string, error) {
	if account == nil || !account.SignedIn() {
		return nil, "", apperrors.NewApplicationError(mappings.AIAccountNeededError, nil)
	}
	token, err := account.AccessToken(context.Background())
	if err != nil || token == "" {
		return nil, "", apperrors.NewApplicationError(mappings.AIAccountNeededError, err)
	}
	provider.URL = account.ChatCompletionsURL()
	provider.Auth = "account"
	return &provider, token, nil
}

func (s *Service) complete(ctx context.Context, request aiprovider.Request) (string, error) {
	text, err := s.client.Complete(ctx, request)
	if reporter, ok := s.client.(interface{ LastUsage() (string, string) }); ok {
		remaining, reset := reporter.LastUsage()
		s.mu.Lock()
		s.usageRemain, s.usageReset = remaining, reset
		s.mu.Unlock()
	}
	if err != nil {
		return "", providerError(err)
	}
	return text, nil
}
