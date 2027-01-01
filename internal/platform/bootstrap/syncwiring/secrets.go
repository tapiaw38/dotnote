package syncwiring

import (
	"context"
	"errors"

	"dotnote/internal/adapters/integrations/cloudaccount"
	"dotnote/internal/adapters/integrations/synccloud"
	"dotnote/internal/platform/synccrypto"
)

type Session struct{ session cloudaccount.Session }

func NewSession(session cloudaccount.Session) Session {
	return Session{session: session}
}

func (s Session) CurrentUserID(ctx context.Context) (string, error) {
	identity, signed := s.session.Current()
	if !signed {
		return "", cloudaccount.ErrSignedOut
	}
	if identity.ID != "" {
		return identity.ID, nil
	}
	account, err := s.session.Account(ctx)
	if err != nil {
		return "", err
	}
	if account.Identity.ID == "" {
		return "", errors.New("cloud identity unavailable")
	}
	return account.Identity.ID, nil
}

type Secrets struct {
	profile string
	session Session
}

func NewSecrets(profile string, session Session) Secrets {
	return Secrets{profile: profile, session: session}
}

func (s Secrets) store() (*synccloud.SecretStore, error) {
	id, err := s.session.CurrentUserID(context.Background())
	if err != nil || id == "" {
		return nil, synccloud.ErrSession
	}
	return synccloud.NewSecretStore(s.profile, id), nil
}

func (s Secrets) SaveLibraryKey(key synccrypto.LibraryKey) error {
	store, err := s.store()
	if err != nil {
		return err
	}
	return store.SaveLibraryKey(key)
}

func (s Secrets) LoadLibraryKey() (synccrypto.LibraryKey, error) {
	store, err := s.store()
	if err != nil {
		return synccrypto.LibraryKey{}, err
	}
	return store.LoadLibraryKey()
}

func (s Secrets) DeleteLibraryKey() error {
	store, err := s.store()
	if err != nil {
		return err
	}
	return store.DeleteLibraryKey()
}

func (s Secrets) SaveRecoveryCode(code synccrypto.RecoveryCode) error {
	store, err := s.store()
	if err != nil {
		return err
	}
	return store.SaveRecoveryCode(code)
}

func (s Secrets) LoadRecoveryCode() (synccrypto.RecoveryCode, error) {
	store, err := s.store()
	if err != nil {
		return synccrypto.RecoveryCode{}, err
	}
	return store.LoadRecoveryCode()
}

func (s Secrets) DeleteRecoveryCode() error {
	store, err := s.store()
	if err != nil {
		return err
	}
	return store.DeleteRecoveryCode()
}
