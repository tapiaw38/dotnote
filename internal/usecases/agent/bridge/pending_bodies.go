package bridge

import "errors"

func (s *Service) WithPendingBodies(fn func([]string) error) error {
	if fn == nil {
		return errors.New("missing pending body operation")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.proposalStore != nil && !s.proposalsLoaded {
		return errors.New("pending proposals could not be loaded")
	}
	bodies := make([]string, 0, len(s.pending))
	for _, proposal := range s.pending {
		bodies = append(bodies, proposal.After)
	}
	return fn(bodies)
}
