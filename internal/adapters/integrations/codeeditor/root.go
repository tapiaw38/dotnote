package codeeditor

import (
	"os"
	"path/filepath"
)

func CodeRoot(folder string) (string, error) {
	resolved, err := filepath.EvalSymlinks(folder)
	if err != nil {
		return "", ErrCodeFileUnavailable
	}
	info, err := os.Stat(resolved)
	if err != nil || !info.IsDir() {
		return "", ErrCodeFileUnavailable
	}
	for current := resolved; ; current = filepath.Dir(current) {
		if info, err := os.Stat(filepath.Join(current, ".git")); err == nil && (info.IsDir() || info.Mode().IsRegular()) {
			return current, nil
		}
		parent := filepath.Dir(current)
		if parent == current {
			return resolved, nil
		}
	}
}
