//go:build !android && !ios

package keyring

import "github.com/zalando/go-keyring"

func platformGet(s *Store, id string) (string, error) {
	value, err := keyring.Get(s.service, s.scope+":"+id)
	if err == keyring.ErrNotFound {
		return "", ErrNotFound
	}
	return value, err
}

func platformSet(s *Store, id, value string) error {
	return keyring.Set(s.service, s.scope+":"+id, value)
}

func platformDelete(s *Store, id string) error {
	err := keyring.Delete(s.service, s.scope+":"+id)
	if err == keyring.ErrNotFound {
		return nil
	}
	return err
}
