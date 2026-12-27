package attachments

import (
	"io"
	"os"

	"dotnote/internal/domain"
	"dotnote/internal/platform/fsutil"
	"dotnote/internal/platform/libraryfile"
)

func (s *Store) ReadSource(path string) ([]byte, error) {
	if libraryfile.Owns(s.profile, path) {
		return nil, ErrInvalidSource
	}
	file, err := fsutil.OpenNoFollow(path, os.O_RDONLY, 0)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() < 1 || info.Size() > domain.MaxAttachmentBytes {
		return nil, ErrInvalidSource
	}
	data, err := io.ReadAll(io.LimitReader(file, domain.MaxAttachmentBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) != info.Size() {
		return nil, ErrInvalidSource
	}
	return data, nil
}
