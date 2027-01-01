package cloudaccount

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"time"

	"dotnote/internal/adapters/integrations/authapi"
	"dotnote/internal/adapters/integrations/coreapi"
	"dotnote/internal/domain"
)

func (s *session) StartSignIn(ctx context.Context) (domain.DeviceChallenge, error) {
	endpoints := s.Endpoints().WithDefaults()
	if !domain.ValidCoreURL(endpoints.CoreURL) {
		return domain.DeviceChallenge{}, ErrSettings
	}
	discovered, linkURL, err := s.core.Config(ctx, endpoints.CoreURL)
	if err != nil {
		return domain.DeviceChallenge{}, err
	}
	endpoints.AuthURL = discovered.AuthURL
	if err := s.SetEndpoints(endpoints); err != nil {
		return domain.DeviceChallenge{}, err
	}
	host, _ := os.Hostname()
	started, err := s.auth.StartDevice(ctx, endpoints.AuthURL, domain.DeviceName(host))
	if err != nil {
		return domain.DeviceChallenge{}, err
	}
	address, ok := domain.LinkAddress(linkURL, started.UserCode)
	if !ok {
		return domain.DeviceChallenge{}, ErrSettings
	}
	s.mu.Lock()
	s.deviceCode = started.DeviceCode
	s.mu.Unlock()
	return domain.DeviceChallenge{UserCode: started.UserCode, LinkURL: address, Interval: started.Interval}, nil
}

func (s *session) PollSignIn(ctx context.Context) (domain.AccountIdentity, bool, error) {
	s.mu.Lock()
	deviceCode := s.deviceCode
	s.mu.Unlock()
	if deviceCode == "" {
		return domain.AccountIdentity{}, false, ErrDeviceIdle
	}
	endpoints := s.Endpoints()
	pending, tokens, identity, err := s.auth.PollDevice(ctx, endpoints.AuthURL, deviceCode)
	if err != nil {
		if errors.Is(err, authapi.ErrDeviceExpired) || errors.Is(err, authapi.ErrDeviceUnknown) {
			s.CancelSignIn()
		}
		return domain.AccountIdentity{}, false, err
	}
	if pending {
		return domain.AccountIdentity{}, true, nil
	}
	s.mu.Lock()
	current := s.deviceCode
	s.mu.Unlock()
	if current != deviceCode {
		return domain.AccountIdentity{}, false, ErrDeviceIdle
	}
	if err := s.storeWhileCurrent(endpoints, deviceCode, tokens, identity); err != nil {
		return domain.AccountIdentity{}, false, err
	}
	s.CancelSignIn()
	me, err := s.auth.Me(ctx, endpoints.AuthURL, tokens.Access)
	if err != nil {
		return domain.AccountIdentity{}, false, err
	}
	s.mu.Lock()
	s.identity = me
	s.mu.Unlock()
	if err := s.ensureProfile(ctx, endpoints, tokens.Access, me); err != nil {
		return domain.AccountIdentity{}, false, err
	}
	return me, false, nil
}

func (s *session) CancelSignIn() {
	s.mu.Lock()
	s.deviceCode = ""
	s.mu.Unlock()
}

func (s *session) SignOut() error {
	s.refreshMu.Lock()
	defer s.refreshMu.Unlock()
	return s.dropSession()
}

func (s *session) dropSession() error {
	s.CancelSignIn()
	if err := s.secrets.Delete(refreshSecret); err != nil {
		return ErrKeyring
	}
	s.mu.Lock()
	s.access = ""
	s.expires = time.Time{}
	s.identity = domain.AccountIdentity{}
	s.mu.Unlock()
	return nil
}

func (s *session) store(tokens authapi.Tokens, identity domain.AccountIdentity) error {
	if err := s.secrets.Set(refreshSecret, tokens.Refresh); err != nil {
		return ErrKeyring
	}
	s.mu.Lock()
	s.access = tokens.Access
	s.expires = tokenExpiry(tokens.Access)
	if identity.ID != "" || identity.Email != "" {
		s.identity = identity
	}
	s.mu.Unlock()
	return nil
}

func (s *session) storeWhileCurrent(endpoints domain.CloudEndpoints, deviceCode string, tokens authapi.Tokens, identity domain.AccountIdentity) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.endpoints != endpoints || s.deviceCode != deviceCode {
		return ErrSettings
	}
	if err := s.secrets.Set(refreshSecret, tokens.Refresh); err != nil {
		return ErrKeyring
	}
	s.access = tokens.Access
	s.expires = tokenExpiry(tokens.Access)
	if identity.ID != "" || identity.Email != "" {
		s.identity = identity
	}
	return nil
}

func (s *session) ensureProfile(ctx context.Context, endpoints domain.CloudEndpoints, token string, identity domain.AccountIdentity) error {
	err := s.core.GetProfile(ctx, endpoints.CoreURL, token)
	if err == nil {
		return nil
	}
	if !errors.Is(err, coreapi.ErrNotFound) {
		return err
	}
	return s.core.CreateProfile(ctx, endpoints.CoreURL, token, identity)
}

func tokenExpiry(token string) time.Time {
	parts := strings.Split(token, ".")
	if len(parts) < 2 {
		return time.Now().Add(14 * time.Minute)
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return time.Now().Add(14 * time.Minute)
	}
	var claims struct {
		Exp int64 `json:"exp"`
	}
	if json.Unmarshal(payload, &claims) != nil || claims.Exp == 0 {
		return time.Now().Add(14 * time.Minute)
	}
	return time.Unix(claims.Exp, 0)
}
