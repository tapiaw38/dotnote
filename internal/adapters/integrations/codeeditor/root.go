package codeeditor

import (
	"os"
	"path/filepath"
)

func (launcher) ValidateFolder(folder string) error {
	home, _ := os.UserHomeDir()
	_, err := CodeFolderRoot(folder, false, home)
	return err
}

func CodeRoot(folder, home string) (string, error) {
	return CodeFolderRoot(folder, true, home)
}

func CodeFolderRoot(folder string, linked bool, home string) (string, error) {
	resolved, err := filepath.EvalSymlinks(folder)
	if err != nil {
		return "", ErrCodeFileUnavailable
	}
	info, err := os.Stat(resolved)
	if err != nil || !info.IsDir() {
		return "", ErrCodeFileUnavailable
	}
	homeRoot := canonical(home)
	filesystemRoot := filepath.VolumeName(resolved) + string(filepath.Separator)
	if samePath(resolved, homeRoot) || samePath(resolved, filesystemRoot) {
		return "", ErrCodeFileUnavailable
	}
	if !linked {
		return resolved, nil
	}
	for current := resolved; ; current = filepath.Dir(current) {
		if !samePath(current, homeRoot) && !samePath(current, filesystemRoot) {
			if info, err := os.Stat(filepath.Join(current, ".git")); err == nil && (info.IsDir() || info.Mode().IsRegular()) {
				return current, nil
			}
		}
		parent := filepath.Dir(current)
		if parent == current || samePath(parent, homeRoot) {
			return resolved, nil
		}
	}
}

func canonical(path string) string {
	if path == "" {
		return ""
	}
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return filepath.Clean(path)
	}
	return resolved
}
