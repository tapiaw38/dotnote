package bridge

import (
	"cmp"
	"slices"
)

type Client struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Project     string `json:"project"`
	ConnectedAt int64  `json:"connectedAt"`
}

type Activity struct {
	Name      string  `json:"name"`
	Type      string  `json:"type"`
	NoteID    *string `json:"noteId"`
	SessionID string  `json:"sessionId"`
	At        int64   `json:"at"`
}

type State struct {
	Enabled              bool       `json:"enabled"`
	SocketPath           string     `json:"socketPath"`
	Books                []string   `json:"books"`
	Writes               bool       `json:"writes"`
	DirectWrite          bool       `json:"directWrite"`
	ShareCustomTemplates bool       `json:"shareCustomTemplates"`
	RestoreOnLaunch      bool       `json:"restoreOnLaunch"`
	Clients              []Client   `json:"clients"`
	Pending              []Proposal `json:"pending"`
	Activity             []Activity `json:"activity"`
	ConnectionSound      bool       `json:"connectionSound"`
	ProposalSound        bool       `json:"proposalSound"`
}

func (s *Service) SetListener(fn func(State)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if fn == nil {
		fn = func(State) {}
	}
	s.onState = fn
}

func (s *Service) Get() State { s.mu.Lock(); defer s.mu.Unlock(); return s.stateLocked() }

func (s *Service) stateLocked() State {
	books := make([]string, 0, len(s.scope))
	for id := range s.scope {
		books = append(books, id)
	}
	clients := []Client{}
	for _, x := range s.sessions {
		if x.Client.Name != "" {
			clients = append(clients, x.Client)
		}
	}
	pending := make([]Proposal, 0, len(s.pending))
	for _, p := range s.pending {
		pending = append(pending, *p)
	}
	slices.Sort(books)
	slices.SortFunc(clients, func(a, b Client) int {
		return cmp.Or(cmp.Compare(a.ConnectedAt, b.ConnectedAt), cmp.Compare(a.ID, b.ID))
	})
	slices.SortFunc(pending, func(a, b Proposal) int {
		return cmp.Or(cmp.Compare(a.CreatedAt, b.CreatedAt), cmp.Compare(a.ID, b.ID))
	})
	activity := append([]Activity(nil), s.activity...)
	if len(activity) > 200 {
		activity = activity[:200]
	}
	writes := s.writes
	if !s.enabledLocked() && s.settingsValue.Enabled {
		books, writes = slices.Clone(s.settingsValue.Books), s.settingsValue.Writes
	}
	return State{Enabled: s.enabledLocked(), SocketPath: s.socketPath, Books: books, Writes: writes, DirectWrite: s.directWrite, ShareCustomTemplates: s.settingsValue.ShareCustomTemplates, RestoreOnLaunch: s.settingsValue.RestoreOnLaunch, Clients: clients, Pending: pending, Activity: activity, ConnectionSound: !s.settingsValue.MuteConnectionSound, ProposalSound: !s.settingsValue.MuteProposalSound}
}

func (s *Service) recordLocked(name, kind, noteID, sessionID string) {
	var id *string
	if noteID != "" {
		copy := noteID
		id = &copy
	}
	s.activity = append([]Activity{{Name: name, Type: kind, NoteID: id, SessionID: sessionID, At: s.now().UnixMilli()}}, s.activity...)
	if len(s.activity) > 200 {
		s.activity = s.activity[:200]
	}
}

func (s *Service) Emit() {
	s.mu.Lock()
	state, fn := s.stateLocked(), s.onState
	s.mu.Unlock()
	fn(state)
}
