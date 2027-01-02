package attachments

func (s *Store) List() ([]CleanupFile, error) {
	var files []CleanupFile
	err := s.WithCleanup(func(cleanup CleanupFiles) error {
		var err error
		files, err = cleanup.List()
		return err
	})
	return files, err
}
