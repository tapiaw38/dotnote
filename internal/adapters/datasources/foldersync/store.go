package foldersync

import (
	"os"
	"path"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"dotnote/internal/domain"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"dotnote/internal/platform/fsutil"
)

type Store struct{ profile string }

func New(profile string) *Store { return &Store{profile: profile} }

func (s *Store) Resolve(path string) (string, error) { return filepath.EvalSymlinks(path) }

func (s *Store) WriteNote(root, rel, body string) error {
	target, err := resolveTarget(root, rel, true)
	if err != nil {
		return err
	}
	if info, err := os.Lstat(target); err == nil && !info.Mode().IsRegular() {
		return apperrors.NewApplicationError(mappings.FolderSyncDestinationError, nil)
	} else if err != nil && !os.IsNotExist(err) {
		return err
	}
	return fsutil.WriteFile(target, []byte(body))
}

func (s *Store) Available(folder string) bool {
	info, err := os.Stat(folder)
	return err == nil && info.IsDir()
}

func (s *Store) Subfolders(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	names := []string{}
	for _, entry := range entries {
		if entry.IsDir() {
			names = append(names, entry.Name())
		}
	}
	return names, nil
}

func (s *Store) IsRepository(dir string) bool {
	_, err := os.Lstat(filepath.Join(dir, ".git"))
	return err == nil
}

func (s *Store) RemoveNote(root, rel string) error {
	target, err := resolveTarget(root, rel, false)
	if err != nil {
		return err
	}
	if err := os.Remove(target); err != nil {
		return err
	}
	real, err := filepath.EvalSymlinks(root)
	if err != nil {
		return err
	}
	for dir := filepath.Dir(target); dir != real && strings.HasPrefix(dir, real); dir = filepath.Dir(dir) {
		if os.Remove(dir) != nil {
			break
		}
	}
	return nil
}

func (s *Store) ReadNote(root, rel string) (string, bool, error) {
	target, err := resolveTarget(root, rel, false)
	if os.IsNotExist(err) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	info, err := os.Lstat(target)
	if os.IsNotExist(err) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	if !info.Mode().IsRegular() || info.Size() > int64(domain.MaxNoteBytes) {
		return "", false, apperrors.NewApplicationError(mappings.FolderSyncUnreadableError, nil)
	}
	b, err := os.ReadFile(target)
	if err != nil {
		return "", false, err
	}
	if !utf8.Valid(b) {
		return "", false, apperrors.NewApplicationError(mappings.FolderSyncEncodingError, nil)
	}
	return strings.TrimPrefix(string(b), "\ufeff"), true, nil
}

func resolveTarget(root, rel string, create bool) (string, error) {
	if filepath.IsAbs(rel) || strings.Contains(rel, "\\") || path.Clean(rel) != rel || rel == "." || strings.HasPrefix(rel, "..") || !filepath.IsLocal(filepath.FromSlash(rel)) {
		return "", apperrors.NewApplicationError(mappings.FolderSyncPathError, nil)
	}
	root, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "", apperrors.NewApplicationError(mappings.FolderSyncUnavailableError, err)
	}
	target := filepath.Join(root, filepath.FromSlash(rel))
	if !strings.HasPrefix(target, root+string(filepath.Separator)) {
		return "", apperrors.NewApplicationError(mappings.FolderSyncPathError, nil)
	}
	parent := root
	for _, part := range strings.Split(filepath.Dir(filepath.FromSlash(rel)), string(filepath.Separator)) {
		if part == "." || part == "" {
			continue
		}
		parent = filepath.Join(parent, part)
		info, err := os.Lstat(parent)
		if err == nil {
			if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
				return "", apperrors.NewApplicationError(mappings.FolderSyncSymlinkError, nil)
			}
			continue
		}
		if !os.IsNotExist(err) || !create {
			return "", err
		}
		if err = os.Mkdir(parent, 0700); err != nil {
			return "", err
		}
	}
	return target, nil
}
