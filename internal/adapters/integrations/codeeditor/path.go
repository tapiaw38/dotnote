package codeeditor

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"dotnote/internal/domain"
)

var ErrCodeFileUnavailable = errors.New("code file is unavailable")

type ResolvedFile struct {
	root string
	link domain.CodeLink
	path string
	info os.FileInfo
}

func resolveFile(root string, link domain.CodeLink) (*ResolvedFile, error) {
	path, err := ResolveCodeFile(root, link)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return nil, ErrCodeFileUnavailable
	}
	return &ResolvedFile{root: root, link: link, path: path, info: info}, nil
}

func (file *ResolvedFile) revalidate() error {
	if file == nil || file.info == nil {
		return ErrCodeFileUnavailable
	}
	path, err := ResolveCodeFile(file.root, file.link)
	if err != nil || path != file.path {
		return ErrCodeFileUnavailable
	}
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() || !os.SameFile(file.info, info) {
		return ErrCodeFileUnavailable
	}
	return nil
}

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
