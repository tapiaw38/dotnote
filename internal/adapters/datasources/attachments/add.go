package attachments

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"dotnote/internal/domain"
	"dotnote/internal/platform/fsutil"
)

func (s *Store) Add(name string, data []byte) (string, string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	id, label, _, err := s.add(name, data)
	return id, label, err
}

func (s *Store) add(name string, data []byte) (id, label string, created bool, err error) {
	if len(data) == 0 || len(data) > domain.MaxAttachmentBytes {
		return "", "", false, ErrInvalidSize
	}
	label = cleanName(name)
	imageExt := RasterExtension(data)
	ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(label)), ".")
	if imageExt != "" {
		ext = imageExt
	} else if !validExtension(ext) || mediaTypes[ext] != "" {
		ext = "bin"
	}
	digest := sha256.Sum256(data)
	id = hex.EncodeToString(digest[:]) + "." + ext
	root, err := s.root(true)
	if err != nil {
		return "", "", false, err
	}
	target := filepath.Join(root, id)
	if existing, err := s.readPath(target); err == nil {
		if !bytes.Equal(existing, data) {
			return "", "", false, errors.New("attachment hash collision or damaged file")
		}
		if err := touchExisting(target); err != nil {
			return "", "", false, err
		}
		return id, label, false, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", "", false, err
	}
	if err := fsutil.WriteFile(target, data); err != nil {
		existing, readErr := s.readPath(target)
		return id, label, readErr == nil && bytes.Equal(existing, data), err
	}
	return id, label, true, nil
}
