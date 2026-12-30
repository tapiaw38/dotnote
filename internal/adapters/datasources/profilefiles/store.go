package profilefiles

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"dotnote/internal/platform/fsutil"
)

var allowed = map[string]bool{"workspace-settings.json": true, "ui-state.json": true, "onboarding.json": true, "code-folders.json": true, "code-editor.json": true}

type Store struct{ dir string }

func New(dir string) Repository { return &Store{dir: dir} }
func (s *Store) Read(name string) ([]byte, error) {
	if !allowed[name] {
		return nil, errors.New("unsupported profile document")
	}
	data, err := os.ReadFile(filepath.Join(s.dir, name))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read profile document: %w", err)
	}
	return data, nil
}
func (s *Store) Write(name string, data []byte) error {
	if !allowed[name] {
		return errors.New("unsupported profile document")
	}
	if err := os.MkdirAll(s.dir, 0o700); err != nil {
		return err
	}
	if err := os.Chmod(s.dir, 0o700); err != nil {
		return err
	}
	if err := fsutil.WriteFile(filepath.Join(s.dir, name), data); err != nil {
		return fmt.Errorf("write profile document: %w", err)
	}
	return nil
}
