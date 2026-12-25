package backupfiles

import (
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"dotnote/internal/platform/fsutil"
)

type Store struct{}

func New() *Store { return &Store{} }
func (s *Store) ReadBackup(path string, limit int64) ([]byte, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, apperrors.NewApplicationError(mappings.BackupNotRegularError, nil)
	}
	if info.Size() > limit {
		return nil, apperrors.NewApplicationError(mappings.BackupTooLargeError, nil)
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data := make([]byte, limit+1)
	n, err := f.Read(data)
	if err != nil && n == 0 {
		return nil, err
	}
	if int64(n) > limit {
		return nil, apperrors.NewApplicationError(mappings.BackupTooLargeError, nil)
	}
	return data[:n], nil
}
func (s *Store) WriteBackup(path string, data []byte, replace bool) error {
	if info, err := os.Lstat(path); err == nil {
		if !info.Mode().IsRegular() {
			return apperrors.NewApplicationError(mappings.BackupDestinationError, nil)
		}
		if !replace {
			return apperrors.NewApplicationError(mappings.BackupExistsError, nil)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return fsutil.WriteFile(path, data)
}
func (s *Store) WriteRecovery(profile, name string, data []byte) (string, error) {
	if filepath.Base(name) != name || strings.Contains(name, "..") {
		return "", fmt.Errorf("invalid recovery name")
	}
	dir := filepath.Join(profile, "backups")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	path := filepath.Join(dir, name+"-recovery.sqlite")
	if err := s.WriteBackup(path, data, false); err != nil {
		return "", err
	}
	return path, nil
}
