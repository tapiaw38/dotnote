package attachments

import (
	"errors"
	"os"
	"path/filepath"
	"time"

	"dotnote/internal/platform/fsutil"
)

type CleanupFile struct {
	ID       string
	Modified time.Time
}

type CleanupFiles interface {
	List() ([]CleanupFile, error)
	Remove(string) error
}

type cleanupFiles struct {
	root string
}

func (s *Store) WithCleanup(fn func(CleanupFiles) error) error {
	if fn == nil {
		return errors.New("missing cleanup operation")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	root, err := s.root(false)
	if errors.Is(err, os.ErrNotExist) {
		return fn(cleanupFiles{root: filepath.Join(s.profile, "attachments")})
	}
	if err != nil {
		return err
	}
	return fn(cleanupFiles{root: root})
}

func (f cleanupFiles) List() ([]CleanupFile, error) {
	dir, err := fsutil.OpenNoFollow(f.root, os.O_RDONLY, 0)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer dir.Close()
	info, err := dir.Stat()
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, errors.New("attachment directory is not a regular directory")
	}
	entries, err := dir.ReadDir(-1)
	if err != nil {
		return nil, err
	}
	files := make([]CleanupFile, 0, len(entries))
	for _, entry := range entries {
		if !idPattern.MatchString(entry.Name()) {
			continue
		}
		info, err := os.Lstat(filepath.Join(f.root, entry.Name()))
		if err != nil {
			return nil, err
		}
		if info.Mode().IsRegular() {
			files = append(files, CleanupFile{ID: entry.Name(), Modified: info.ModTime()})
		}
	}
	return files, nil
}

func (f cleanupFiles) Remove(id string) error {
	if !idPattern.MatchString(id) {
		return errors.New("invalid attachment ID")
	}
	target := filepath.Join(f.root, id)
	info, err := os.Lstat(target)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return errors.New("attachment is not a regular file")
	}
	return os.Remove(target)
}
