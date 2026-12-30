package codeeditor

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"dotnote/internal/domain"
)

var ErrCodeFileUnavailable = errors.New("code file is unavailable")

func ResolveCodeFile(root string, link domain.CodeLink) (string, error) {
	if err := link.Validate(); err != nil {
		return "", ErrCodeFileUnavailable
	}
	resolvedRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "", ErrCodeFileUnavailable
	}
	rootInfo, err := os.Stat(resolvedRoot)
	if err != nil || !rootInfo.IsDir() {
		return "", ErrCodeFileUnavailable
	}
	candidate, err := filepath.EvalSymlinks(filepath.Join(resolvedRoot, filepath.FromSlash(link.Path)))
	if err != nil {
		return "", ErrCodeFileUnavailable
	}
	relative, err := filepath.Rel(resolvedRoot, candidate)
	if err != nil || relative == "." || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) || filepath.IsAbs(relative) {
		return "", ErrCodeFileUnavailable
	}
	info, err := os.Stat(candidate)
	if err != nil || !info.Mode().IsRegular() {
		return "", ErrCodeFileUnavailable
	}
	return candidate, nil
}
