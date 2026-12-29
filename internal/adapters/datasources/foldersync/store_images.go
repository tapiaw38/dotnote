package foldersync

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	attachmentstore "dotnote/internal/adapters/datasources/attachments"
	"dotnote/internal/domain"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

type (
	LinkedImage struct {
		Data    []byte
		Type    string
		Version string
	}
)

func (s *Store) ReadImage(folder, rel string, probe bool) (LinkedImage, error) {
	none := LinkedImage{}
	refused := apperrors.NewApplicationError(mappings.FolderSyncNotImageError, nil)
	if resolved, err := filepath.EvalSymlinks(folder); err != nil || resolved != folder {
		return none, refused
	}
	root, err := os.OpenRoot(folder)
	if err != nil {
		return none, err
	}
	defer root.Close()
	parts := strings.Split(rel, "/")
	var info os.FileInfo
	for i := range parts {
		info, err = root.Lstat(strings.Join(parts[:i+1], "/"))
		if err != nil {
			return none, err
		}
		if last := i == len(parts)-1; last && !info.Mode().IsRegular() || !last && !info.IsDir() {
			return none, refused
		}
	}
	file, err := root.OpenFile(rel, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return none, err
	}
	defer file.Close()
	opened, err := file.Stat()
	if err != nil || !os.SameFile(info, opened) || opened.Size() > domain.MaxAttachmentBytes {
		return none, refused
	}
	limit := int64(domain.MaxAttachmentBytes + 1)
	if probe {
		limit = 64
	}
	data, err := io.ReadAll(io.LimitReader(file, limit))
	if err != nil || len(data) > domain.MaxAttachmentBytes {
		return none, refused
	}
	ext := attachmentstore.RasterExtension(data)
	if ext == "" {
		return none, refused
	}
	if ext == "jpg" {
		ext = "jpeg"
	}
	image := LinkedImage{Type: "image/" + ext, Version: fmt.Sprintf("%d-%d", opened.ModTime().UnixNano(), opened.Size())}
	if !probe {
		image.Data = data
	}
	return image, nil
}
