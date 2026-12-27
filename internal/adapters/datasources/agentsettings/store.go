package agentsettings

import (
	"encoding/json"
	"os"
	"path/filepath"

	"dotnote/internal/domain"
	"dotnote/internal/platform/fsutil"
)

type (
	Store struct{ profile string }

	agentSettingsJSON struct {
		RestoreOnLaunch      bool     `json:"restoreOnLaunch"`
		Enabled              bool     `json:"enabled"`
		Books                []string `json:"books"`
		Writes               bool     `json:"writes"`
		DirectWrite          bool     `json:"directWrite,omitempty"`
		ShareCustomTemplates bool     `json:"shareCustomTemplates,omitempty"`
		MuteConnectionSound  bool     `json:"muteConnectionSound,omitempty"`
		MuteProposalSound    bool     `json:"muteProposalSound,omitempty"`
	}
)

func New(profile string) *Store { return &Store{profile: profile} }

func (s *Store) Load() (domain.AgentSettings, error) {
	path := filepath.Join(s.profile, "agent-bridge-settings.json")
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return domain.AgentSettings{}, nil
	}
	if err != nil {
		return domain.AgentSettings{}, err
	}
	var raw agentSettingsJSON
	if json.Unmarshal(data, &raw) != nil {
		return domain.AgentSettings{}, nil
	}
	v := domain.AgentSettings(raw)
	if !v.RestoreOnLaunch {
		return domain.AgentSettings{DirectWrite: v.DirectWrite, ShareCustomTemplates: v.ShareCustomTemplates, MuteConnectionSound: v.MuteConnectionSound, MuteProposalSound: v.MuteProposalSound}, nil
	}
	seen := map[string]bool{}
	books := []string{}
	for _, id := range v.Books {
		if id != "" && !seen[id] && len(books) < 100 {
			books = append(books, id)
			seen[id] = true
		}
	}
	v.Books = books
	v.Enabled = v.Enabled && len(books) > 0
	return v, nil
}

func (s *Store) Save(v domain.AgentSettings) error {
	if err := os.MkdirAll(s.profile, 0700); err != nil {
		return err
	}
	if !v.RestoreOnLaunch {
		v = domain.AgentSettings{RestoreOnLaunch: false, DirectWrite: v.DirectWrite, ShareCustomTemplates: v.ShareCustomTemplates, MuteConnectionSound: v.MuteConnectionSound, MuteProposalSound: v.MuteProposalSound}
	}
	data, err := json.MarshalIndent(agentSettingsJSON(v), "", "  ")
	if err != nil {
		return err
	}
	return fsutil.WriteFile(filepath.Join(s.profile, "agent-bridge-settings.json"), append(data, '\n'))
}
