package bridge

import (
	"sync"
	"time"

	"dotnote/internal/domain"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"dotnote/internal/usecases/agent/core"

	"github.com/google/uuid"
)

type Settings = domain.AgentSettings

type session struct {
	Client       Client
	Versions     map[string]version
	VersionOrder []string
}

type NoteSynchronizer interface {
	SyncNote(noteID string, expectedUpdatedAt float64, authorize func() bool) (string, error)
}

type Service struct {
	mu           sync.Mutex
	library      Library
	attachments  AttachmentStore
	synchronizer NoteSynchronizer
	outline      func(string) []core.Section
	backlinks    BacklinkSource
	linker       FolderLinker
	outcomes     map[string]outcome
	outcomeOrder []string
	sounds       Sounds
	seen         map[presence]time.Time

	lastConnectionSound time.Time
	lastProposalSound   time.Time
	settings            SettingsStore
	proposalStore       ProposalStore
	proposalsLoaded     bool
	socketPath          string
	settingsValue       Settings
	scope               map[string]bool
	writes              bool
	directWrite         bool
	sessions            map[string]*session
	pending             map[string]*Proposal
	activity            []Activity
	onState             func(State)
	onLibrary           func()
	now                 func() time.Time
}

func New(library Library, settings SettingsStore, socketPath string) *Service {
	stored, _ := settings.Load()
	return &Service{library: library, settings: settings, socketPath: socketPath, settingsValue: stored, directWrite: stored.DirectWrite, scope: map[string]bool{}, sessions: map[string]*session{}, pending: map[string]*Proposal{}, outcomes: map[string]outcome{}, seen: map[presence]time.Time{}, onState: func(State) {}, now: time.Now}
}

func (s *Service) WithClock(now func() time.Time) { s.mu.Lock(); defer s.mu.Unlock(); s.now = now }

func (s *Service) SetLibraryListener(fn func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.onLibrary = fn
}

func (s *Service) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.disconnectLocked()
}

func (s *Service) disconnectLocked() {
	s.sessions = map[string]*session{}
}

func (s *Service) sessionLibraryLocked(sessionID string) (*session, *domain.Library, error) {
	if !s.enabledLocked() {
		return nil, nil, apperrors.NewApplicationError(mappings.AgentAccessForbiddenError, nil)
	}
	client := s.sessions[sessionID]
	if client == nil || client.Client.Name == "" {
		return nil, nil, apperrors.NewApplicationError(mappings.AgentSessionInvalidError, nil)
	}
	lib, err := s.library.Load()
	if err != nil {
		return nil, nil, err
	}
	return client, lib, nil
}

func (s *Service) NewSession() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	id := uuid.NewString()
	s.sessions[id] = &session{Client: Client{ID: id}, Versions: map[string]version{}, VersionOrder: []string{}}
	return id
}

func (s *Service) DropSession(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if c := s.sessions[id]; c != nil {
		delete(s.sessions, id)
		if c.Client.Name != "" {
			s.seenLocked(presence{c.Client.Name, c.Client.Project}, s.now())
			s.recordLocked(c.Client.Name, "disconnected", "", id)
		}
	}
}

func (s *Service) SetProposalStore(store ProposalStore) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.proposalStore = store
	s.proposalsLoaded = false
	s.restorePendingLocked()
}

func (s *Service) SetAttachments(store AttachmentStore) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.attachments = store
}

func (s *Service) SetNoteSynchronizer(synchronizer NoteSynchronizer) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.synchronizer = synchronizer
}
