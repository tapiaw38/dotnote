package attachments

import (
	"errors"
	"os"
	"path/filepath"
)

func (s *Store) AddWithCommit(name string, data []byte, commit func(id, label string) error) (string, string, error) {
	if commit == nil {
		return "", "", errors.New("missing attachment commit")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	id, label, created, err := s.add(name, data)
	if err == nil {
		err = commit(id, label)
	}
	if err != nil {
		if created {
			root, rootErr := s.root(false)
			if rootErr != nil || os.Remove(filepath.Join(root, id)) != nil {
				return "", "", errors.New("could not roll back the new attachment")
			}
		}
		return "", "", err
	}
	return id, label, nil
}
