package attachments

import "dotnote/internal/platform/fsutil"

func (s *Store) WriteCopy(path string, data []byte) error {
	return fsutil.WriteFile(path, data)
}
