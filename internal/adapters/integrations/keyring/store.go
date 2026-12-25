package keyring

import (
	"crypto/sha256"
	"encoding/hex"

	"github.com/zalando/go-keyring"
)

const service = "dotnote-ai"

type Store struct {
	service string
	scope   string
}

func New(profile string) *Store { return NewNamed(service, profile) }
func NewNamed(serviceName, profile string) *Store {
	sum := sha256.Sum256([]byte(profile))
	return &Store{service: serviceName, scope: hex.EncodeToString(sum[:])}
}
func (s *Store) Get(id string) (string, error) { return keyring.Get(s.service, s.scope+":"+id) }
func (s *Store) Set(id, value string) error    { return keyring.Set(s.service, s.scope+":"+id, value) }
func (s *Store) Delete(id string) error {
	err := keyring.Delete(s.service, s.scope+":"+id)
	if err == keyring.ErrNotFound {
		return nil
	}
	return err
}
