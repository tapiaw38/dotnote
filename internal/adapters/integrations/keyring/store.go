package keyring

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"sync/atomic"
)

const service = "dotnote-ai"

var ErrNotFound = errors.New("secret not found")

type Store struct {
	service string
	scope   string
}

var host atomic.Pointer[Secrets]

func New(profile string) *Store { return NewNamed(service, profile) }

func NewNamed(serviceName, profile string) *Store {
	sum := sha256.Sum256([]byte(profile))
	return &Store{service: serviceName, scope: hex.EncodeToString(sum[:])}
}

func UseHost(secrets Secrets) {
	if secrets == nil {
		host.Store(nil)
		return
	}
	host.Store(&secrets)
}

func (s *Store) account(id string) string {
	return s.service + ":" + s.scope + ":" + id
}

func (s *Store) Get(id string) (string, error) {
	if secrets := hostSecrets(); secrets != nil {
		return hostGet(secrets, s.account(id))
	}
	return platformGet(s, id)
}

func (s *Store) Set(id, value string) error {
	if secrets := hostSecrets(); secrets != nil {
		return secrets.Set(s.account(id), value)
	}
	return platformSet(s, id, value)
}

func (s *Store) Delete(id string) error {
	if secrets := hostSecrets(); secrets != nil {
		return secrets.Delete(s.account(id))
	}
	return platformDelete(s, id)
}

func hostSecrets() Secrets {
	secrets := host.Load()
	if secrets == nil {
		return nil
	}
	return *secrets
}

func hostGet(secrets Secrets, key string) (string, error) {
	value, err := secrets.Get(key)
	if err != nil {
		return "", err
	}
	if value == "" {
		return "", ErrNotFound
	}
	return value, nil
}
