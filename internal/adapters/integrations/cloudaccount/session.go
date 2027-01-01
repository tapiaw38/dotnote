package cloudaccount

import (
	"context"
	"errors"
	"sync"
	"time"

	"dotnote/internal/adapters/integrations/authapi"
	"dotnote/internal/adapters/integrations/coreapi"
	"dotnote/internal/adapters/integrations/keyring"
	"dotnote/internal/domain"
)

var (
	ErrSignedOut    = errors.New("cloud session required")
	ErrSessionEnded = errors.New("cloud session ended")
	ErrKeyring      = errors.New("cloud session keyring unavailable")
	ErrSettings     = errors.New("cloud service URLs missing")
	ErrDeviceIdle   = errors.New("device sign-in is not waiting")
)

const refreshSecret = "refresh-token"

type (
	Session interface {
		StartSignIn(context.Context) (domain.DeviceChallenge, error)
		PollSignIn(context.Context) (domain.AccountIdentity, bool, error)
		CancelSignIn()
		SignOut() error
		Current() (domain.AccountIdentity, bool)
		AccessToken(context.Context) (string, error)
		Endpoints() domain.CloudEndpoints
		SetEndpoints(domain.CloudEndpoints) error
		Account(context.Context) (domain.CloudAccount, error)
		ChatCompletionsURL() string
		SignedIn() bool
	}

	session struct {
		mu         sync.Mutex
		refreshMu  sync.Mutex
		auth       authapi.Client
		core       coreapi.Client
		secrets    keyring.Secrets
		endpoints  domain.CloudEndpoints
		access     string
		expires    time.Time
		identity   domain.AccountIdentity
		deviceCode string
	}
)

func New(auth authapi.Client, core coreapi.Client, secrets keyring.Secrets, endpoints domain.CloudEndpoints) Session {
	return &session{auth: auth, core: core, secrets: secrets, endpoints: endpoints.Normalized()}
}

func (s *session) Endpoints() domain.CloudEndpoints {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.endpoints
}

func (s *session) SetEndpoints(endpoints domain.CloudEndpoints) error {
	normalized := endpoints.Normalized()
	if !normalized.Valid() {
		return ErrSettings
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.endpoints = normalized
	return nil
}

func (s *session) ChatCompletionsURL() string {
	return s.Endpoints().CoreURL + "/ai/chat/completions"
}

func (s *session) SignedIn() bool {
	if _, signedIn := s.Current(); signedIn {
		return true
	}
	_, err := s.secrets.Get(refreshSecret)
	return secretUnavailable(err)
}

func (s *session) Current() (domain.AccountIdentity, bool) {
	s.mu.Lock()
	identity := s.identity
	access := s.access
	s.mu.Unlock()
	if access != "" {
		return identity, true
	}
	refresh, err := s.secrets.Get(refreshSecret)
	if secretUnavailable(err) {
		return identity, identity.ID != ""
	}
	return identity, err == nil && refresh != ""
}

func secretUnavailable(err error) bool {
	return err != nil && !errors.Is(err, keyring.ErrNotFound) && !errors.Is(err, ErrSignedOut)
}
