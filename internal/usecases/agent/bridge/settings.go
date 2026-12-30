package bridge

import (
	"slices"

	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

type SettingsStore interface {
	Load() (Settings, error)
	Save(Settings) error
}

func (s *Service) Configure(enabled bool, books []string, writes bool, restore *bool, permissions ...bool) (State, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	nextRestore := s.settingsValue.RestoreOnLaunch
	if restore != nil {
		nextRestore = *restore
	}
	nextDirect := s.settingsValue.DirectWrite
	if len(permissions) > 0 {
		nextDirect = permissions[0]
	}
	nextShareTemplates := s.settingsValue.ShareCustomTemplates
	if len(permissions) > 1 {
		nextShareTemplates = permissions[1]
	}
	if enabled {
		if len(books) == 0 || len(books) > 100 {
			return s.stateLocked(), apperrors.NewApplicationError(mappings.AgentBooksInvalidError, nil)
		}
		lib, err := s.library.Load()
		if err != nil {
			return s.stateLocked(), err
		}
		valid := map[string]bool{}
		for _, b := range lib.Notebooks {
			valid[b.ID] = true
		}
		seen := map[string]bool{}
		for _, id := range books {
			if !valid[id] {
				return s.stateLocked(), apperrors.NewApplicationError(mappings.AgentBooksInvalidError, nil)
			}
			seen[id] = true
		}
		unique := make([]string, 0, len(seen))
		for _, id := range books {
			if seen[id] {
				unique = append(unique, id)
				delete(seen, id)
			}
		}
		books = unique
	}
	stored := Settings{RestoreOnLaunch: nextRestore, Enabled: enabled, Books: append([]string(nil), books...), Writes: writes, DirectWrite: nextDirect, ShareCustomTemplates: nextShareTemplates}
	if !nextRestore {
		stored = Settings{RestoreOnLaunch: false, DirectWrite: nextDirect, ShareCustomTemplates: nextShareTemplates}
	}
	stored.MuteConnectionSound = s.settingsValue.MuteConnectionSound
	stored.MuteProposalSound = s.settingsValue.MuteProposalSound
	if err := s.settings.Save(stored); err != nil {
		return s.stateLocked(), apperrors.NewApplicationError(mappings.AgentStartupInternalError, nil)
	}
	s.settingsValue = stored
	s.directWrite = nextDirect
	if !enabled {
		s.revokeLocked()
		s.clearPendingLocked()
		return s.stateLocked(), nil
	}
	s.scope = map[string]bool{}
	for _, id := range books {
		s.scope[id] = true
	}
	s.writes = writes
	s.restorePendingLocked()
	for _, proposal := range s.pending {
		if proposal.Kind == notebookProposal && (!s.writes || !s.scope[proposal.NotebookID]) {
			s.closeLocked(proposal, outcome{status: "failed", message: "The notebook could not be created because agent access changed."}, "failed")
		}
	}
	s.persistPendingLocked()
	return s.stateLocked(), nil
}

func (s *Service) RestoreSaved() (State, error) {
	s.mu.Lock()
	saved := s.settingsValue
	s.mu.Unlock()
	if !saved.RestoreOnLaunch || !saved.Enabled {
		return s.Get(), nil
	}
	lib, err := s.library.Load()
	if err != nil {
		return s.Get(), err
	}
	valid := map[string]bool{}
	for _, b := range lib.Notebooks {
		valid[b.ID] = true
	}
	books := []string{}
	for _, id := range saved.Books {
		if valid[id] && !slices.Contains(books, id) {
			books = append(books, id)
		}
	}
	if len(books) == 0 {
		saved.Enabled = false
		saved.Books = []string{}
		saved.Writes = false
		if err = s.settings.Save(saved); err != nil {
			return s.Get(), err
		}
		s.mu.Lock()
		s.settingsValue = saved
		s.mu.Unlock()
		return s.Get(), nil
	}
	restore := true
	return s.Configure(true, books, saved.Writes, &restore, saved.DirectWrite)
}

func (s *Service) Suspend() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.revokeLocked()
}

func (s *Service) revokeLocked() {
	s.scope = map[string]bool{}
	s.writes = false
	s.disconnectLocked()
	s.pending = map[string]*Proposal{}
}

func (s *Service) enabledLocked() bool { return len(s.scope) > 0 }

func (s *Service) directWriteLocked() bool {
	return Settings{Enabled: s.enabledLocked(), Writes: s.writes, DirectWrite: s.directWrite}.AllowsDirectWrite()
}
