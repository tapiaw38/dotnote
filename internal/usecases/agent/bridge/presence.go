package bridge

import (
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"time"
)

const (
	connectionQuiet = 10 * time.Minute
	connectionGap   = 3 * time.Second
	proposalWindow  = 10 * time.Second
)

type Sounds interface {
	Connected()
	Proposed()
	Preview(proposal bool)
}

type presence struct{ name, project string }

func (s *Service) SetSounds(sounds Sounds) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sounds = sounds
}

func (s *Service) MuteConnectionSound(mute bool) (State, error) {
	return s.saveSoundSetting(func(v *Settings) { v.MuteConnectionSound = mute })
}

func (s *Service) MuteProposalSound(mute bool) (State, error) {
	return s.saveSoundSetting(func(v *Settings) { v.MuteProposalSound = mute })
}

func (s *Service) saveSoundSetting(change func(*Settings)) (State, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	next := s.settingsValue
	change(&next)
	if err := s.settings.Save(next); err != nil {
		return s.stateLocked(), apperrors.NewApplicationError(mappings.AgentSoundInternalError, nil)
	}
	s.settingsValue = next
	return s.stateLocked(), nil
}

func (s *Service) PreviewSound(proposal bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.sounds != nil {
		s.sounds.Preview(proposal)
	}
}

func (s *Service) proposedLocked() {
	now := s.now()
	if s.settingsValue.MuteProposalSound || s.sounds == nil || now.Sub(s.lastProposalSound) < proposalWindow {
		return
	}
	s.lastProposalSound = now
	s.sounds.Proposed()
}

func (s *Service) connectedLocked(sessionID string, client Client) {
	who := presence{client.Name, client.Project}
	now := s.now()
	seen, known := s.seen[who]
	quiet := known && now.Sub(seen) < connectionQuiet
	for id, other := range s.sessions {
		if id != sessionID && other.Client.Name == who.name && other.Client.Project == who.project {
			quiet = true
		}
	}
	s.seenLocked(who, now)
	if quiet || s.settingsValue.MuteConnectionSound || s.sounds == nil || now.Sub(s.lastConnectionSound) < connectionGap {
		return
	}
	s.lastConnectionSound = now
	s.sounds.Connected()
}

func (s *Service) seenLocked(who presence, now time.Time) {
	for other, at := range s.seen {
		if now.Sub(at) >= connectionQuiet {
			delete(s.seen, other)
		}
	}
	if s.seen == nil {
		s.seen = map[presence]time.Time{}
	}
	s.seen[who] = now
}
