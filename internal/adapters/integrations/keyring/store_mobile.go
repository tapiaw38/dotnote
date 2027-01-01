//go:build android || ios

package keyring

func platformGet(s *Store, id string) (string, error) {
	secrets := hostSecrets()
	if secrets == nil {
		return "", ErrNotFound
	}
	return hostGet(secrets, s.account(id))
}

func platformSet(s *Store, id, value string) error {
	secrets := hostSecrets()
	if secrets == nil {
		return ErrNotFound
	}
	return secrets.Set(s.account(id), value)
}

func platformDelete(s *Store, id string) error {
	secrets := hostSecrets()
	if secrets == nil {
		return nil
	}
	return secrets.Delete(s.account(id))
}
