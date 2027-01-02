package engine

func (s *Service) WithCleanupLock(fn func() error) (bool, error) {
	if !s.operation.TryLock() {
		return false, nil
	}
	defer s.operation.Unlock()
	return true, fn()
}
