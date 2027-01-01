package wailsadapter

import (
	"context"
	"errors"

	"dotnote/internal/adapters/integrations/cloudaccount"
	"dotnote/internal/adapters/integrations/synccloud"
	"dotnote/internal/platform/synccrypto"
)

type syncSession struct{ session cloudaccount.Session }

func (s syncSession) CurrentUserID(ctx context.Context) (string, error) {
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

type syncSecrets struct {
	profile string
	session syncSession
}

func (s syncSecrets) store() (*synccloud.SecretStore, error) {
	id, err := s.session.CurrentUserID(context.Background())
	if err != nil || id == "" {
		return nil, synccloud.ErrSession
	}
	return synccloud.NewSecretStore(s.profile, id), nil
}
func (s syncSecrets) SaveLibraryKey(key synccrypto.LibraryKey) error {
	store, err := s.store()
	if err != nil {
		return err
	}
	return store.SaveLibraryKey(key)
}
func (s syncSecrets) LoadLibraryKey() (synccrypto.LibraryKey, error) {
	store, err := s.store()
	if err != nil {
		return synccrypto.LibraryKey{}, err
	}
	return store.LoadLibraryKey()
}
func (s syncSecrets) DeleteLibraryKey() error {
	store, err := s.store()
	if err != nil {
		return err
	}
	return store.DeleteLibraryKey()
}
func (s syncSecrets) SaveRecoveryCode(code synccrypto.RecoveryCode) error {
	store, err := s.store()
	if err != nil {
		return err
	}
	return store.SaveRecoveryCode(code)
}
func (s syncSecrets) LoadRecoveryCode() (synccrypto.RecoveryCode, error) {
	store, err := s.store()
	if err != nil {
		return synccrypto.RecoveryCode{}, err
	}
	return store.LoadRecoveryCode()
}
func (s syncSecrets) DeleteRecoveryCode() error {
	store, err := s.store()
	if err != nil {
		return err
	}
	return store.DeleteRecoveryCode()
}
