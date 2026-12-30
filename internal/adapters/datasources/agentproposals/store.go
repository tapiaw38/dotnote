package agentproposals

import (
	"os"
	"path/filepath"

	"dotnote/internal/platform/fsutil"
)

type Store struct {
	path string
}

func New(profileDir string) *Store {
	return &Store{path: filepath.Join(profileDir, "agent-proposals.json")}
}

func (s *Store) Load() ([]byte, error) {
	return os.ReadFile(s.path)
}

func (s *Store) Save(data []byte) error {
	return fsutil.WriteFile(s.path, data)
}

func (s *Store) Clear() error {
	err := os.Remove(s.path)
	if os.IsNotExist(err) {
		return nil
	}
	return err
}
