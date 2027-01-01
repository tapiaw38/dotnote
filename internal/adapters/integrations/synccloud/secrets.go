package synccloud

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"io"

	"dotnote/internal/adapters/integrations/keyring"
	"dotnote/internal/platform/synccrypto"
)

type SecretStore struct {
	secrets   keyring.Secrets
	userScope string
}

func NewSecretStore(profile, userID string) *SecretStore {
	return NewSecretStoreWithBackend(keyring.NewNamed("dotnote-sync", profile), userID)
}

func NewSecretStoreWithBackend(backend keyring.Secrets, userID string) *SecretStore {
	digest := sha256.Sum256([]byte(userID))
	return &SecretStore{secrets: backend, userScope: hex.EncodeToString(digest[:])}
}

func (s *SecretStore) Format(state fmt.State, verb rune) { _, _ = io.WriteString(state, "[REDACTED]") }

func (s *SecretStore) SaveLibraryKey(key synccrypto.LibraryKey) error {
	if s.secrets == nil || s.secrets.Set(s.userScope+":library-key", base64.StdEncoding.EncodeToString(key.Bytes())) != nil {
		return ErrKeyring
	}
	return nil
}

func (s *SecretStore) LoadLibraryKey() (synccrypto.LibraryKey, error) {
	if s.secrets == nil {
		return synccrypto.LibraryKey{}, ErrKeyring
	}
	value, err := s.secrets.Get(s.userScope + ":library-key")
	if err != nil {
		return synccrypto.LibraryKey{}, ErrKeyring
	}
	raw, err := base64.StdEncoding.DecodeString(value)
	if err != nil {
		return synccrypto.LibraryKey{}, ErrKeyring
	}
	key, err := synccrypto.LibraryKeyFromBytes(raw)
	if err != nil {
		return synccrypto.LibraryKey{}, ErrKeyring
	}
	return key, nil
}

func (s *SecretStore) DeleteLibraryKey() error {
	if s.secrets == nil || s.secrets.Delete(s.userScope+":library-key") != nil {
		return ErrKeyring
	}
	return nil
}

func (s *SecretStore) SaveRecoveryCode(code synccrypto.RecoveryCode) error {
	if s.secrets == nil || s.secrets.Set(s.userScope+":recovery-code", synccrypto.FormatRecoveryCode(code)) != nil {
		return ErrKeyring
	}
	return nil
}

func (s *SecretStore) LoadRecoveryCode() (synccrypto.RecoveryCode, error) {
	if s.secrets == nil {
		return synccrypto.RecoveryCode{}, ErrKeyring
	}
	value, err := s.secrets.Get(s.userScope + ":recovery-code")
	if err != nil {
		return synccrypto.RecoveryCode{}, ErrKeyring
	}
	code, err := synccrypto.ParseRecoveryCode(value)
	if err != nil {
		return synccrypto.RecoveryCode{}, ErrKeyring
	}
	return code, nil
}

func (s *SecretStore) DeleteRecoveryCode() error {
	if s.secrets == nil || s.secrets.Delete(s.userScope+":recovery-code") != nil {
		return ErrKeyring
	}
	return nil
}
