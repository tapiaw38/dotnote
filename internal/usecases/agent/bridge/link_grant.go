package bridge

import (
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"slices"
)

func (s *Service) grant(p *Proposal, created []string) (func(), error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.pending[p.ID] != p || !s.writes || !s.scope[p.NotebookID] {
		return nil, apperrors.NewApplicationError(mappings.AgentAccessChangedConflictError, nil)
	}
	if p.Link.Name == "" {
		lib, err := s.library.Load()
		if err != nil {
			return nil, err
		}
		if s.hidesUnshared(lib, p.NotebookID, created) {
			return nil, errUnsharedInside
		}
	}
	undo, err := s.grantLocked(created)
	if err != nil {
		return nil, err
	}
	return func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		undo()
	}, nil
}

func (s *Service) grantLocked(created []string) (func(), error) {
	if len(s.scope)+len(created) > maxBooks {
		return nil, apperrors.NewApplicationError(mappings.AgentShareLimitConflictError, nil)
	}
	previous := s.settingsValue
	if previous.RestoreOnLaunch && len(created) > 0 {
		next := previous
		next.Books = append(slices.Clone(previous.Books), created...)
		if err := s.settings.Save(next); err != nil {
			return nil, apperrors.NewApplicationError(mappings.AgentShareInternalError, nil)
		}
		s.settingsValue = next
	}
	for _, id := range created {
		s.scope[id] = true
	}
	return func() {
		for _, id := range created {
			delete(s.scope, id)
		}
		if previous.RestoreOnLaunch && len(created) > 0 && s.settings.Save(previous) == nil {
			s.settingsValue = previous
		}
	}, nil
}

func (s *Service) rememberLocked(id string, value outcome) {
	s.outcomes[id] = value
	s.outcomeOrder = append(s.outcomeOrder, id)
	for len(s.outcomeOrder) > maxOutcomes {
		delete(s.outcomes, s.outcomeOrder[0])
		s.outcomeOrder = s.outcomeOrder[1:]
	}
}
