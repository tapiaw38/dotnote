package attachments

import (
	"os"
	"path/filepath"
)

func (s *Store) Has(id string) bool {
	if !idPattern.MatchString(id) {
		return false
	}
	root, err := s.root(false)
	if err != nil {
		return false
	}
	info, err := os.Lstat(filepath.Join(root, id))
	return err == nil && info.Mode().IsRegular()
}
