package engine

import (
	"maps"
	"slices"
)

func (s *Service) Status() []Binding {
	s.mu.Lock()
	defer s.mu.Unlock()
	bindings := s.status()
	for i := range bindings {
		bindings[i].Branch = s.branches[bindings[i].NotebookID]
	}
	return bindings
}

func (s *Service) SetImportListener(fn func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.onImport = fn
}

func (s *Service) SetStateListener(fn func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.onState = fn
}

func (s *Service) notifyState(before map[string]string) {
	s.mu.Lock()
	listener, changed := s.onState, !maps.Equal(before, s.states())
	s.mu.Unlock()
	if changed && listener != nil {
		listener()
	}
}

func (s *Service) states() map[string]string {
	states := map[string]string{}
	for _, b := range s.bindings {
		states[b.NotebookID] = b.State + "\x00" + s.branches[b.NotebookID]
		for _, p := range slices.Sorted(maps.Keys(b.Files)) {
			if b.Files[p].Missing {
				states[b.NotebookID] += "\x00" + p
			}
		}
	}
	return states
}

func (s *Service) status() []Binding {
	out := make([]Binding, len(s.bindings))
	for i, binding := range s.bindings {
		out[i] = binding
		out[i].Files = maps.Clone(binding.Files)
		out[i].Only = append([]string(nil), binding.Only...)
	}
	return out
}
