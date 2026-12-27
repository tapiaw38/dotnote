package aisettings

import (
	"encoding/json"
	"os"
	"path/filepath"

	"dotnote/internal/domain"
	"dotnote/internal/platform/fsutil"
)

type (
	Store struct{ profile string }

	aiProviderJSON struct {
		ID         string `json:"id"`
		Name       string `json:"name"`
		Model      string `json:"model"`
		FastModel  string `json:"fastModel"`
		URL        string `json:"url,omitempty"`
		Auth       string `json:"auth,omitempty"`
		Custom     bool   `json:"custom,omitempty"`
		Configured bool   `json:"configured"`
	}

	aiConfigJSON struct {
		Active             string           `json:"active"`
		Pending            string           `json:"pending,omitempty"`
		PendingSuggestions bool             `json:"pendingSuggestions,omitempty"`
		Suggestions        bool             `json:"suggestions"`
		LinkedContext      bool             `json:"linkedContext,omitempty"`
		Providers          []aiProviderJSON `json:"providers"`
	}
)

func New(profile string) *Store { return &Store{profile: profile} }

func (s *Store) Load() (domain.AIConfig, error) {
	path := filepath.Join(s.profile, "ai-settings.json")
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return s.importLegacy()
	}
	if err != nil {
		return domain.AIConfig{}, err
	}
	var raw aiConfigJSON
	if err = json.Unmarshal(data, &raw); err != nil {
		return domain.AIConfig{}, nil
	}
	var providers []domain.AIProvider
	if raw.Providers != nil {
		providers = make([]domain.AIProvider, len(raw.Providers))
		for i, p := range raw.Providers {
			providers[i] = domain.AIProvider(p)
		}
	}
	return domain.AIConfig{
		Active:             raw.Active,
		Pending:            raw.Pending,
		PendingSuggestions: raw.PendingSuggestions,
		Suggestions:        raw.Suggestions,
		LinkedContext:      raw.LinkedContext,
		Providers:          providers,
	}, nil
}

func (s *Store) Save(value domain.AIConfig) error {
	if err := os.MkdirAll(s.profile, 0700); err != nil {
		return err
	}
	var providers []aiProviderJSON
	if value.Providers != nil {
		providers = make([]aiProviderJSON, len(value.Providers))
		for i, p := range value.Providers {
			providers[i] = aiProviderJSON(p)
		}
	}
	data, err := json.MarshalIndent(aiConfigJSON{
		Active:             value.Active,
		Pending:            value.Pending,
		PendingSuggestions: value.PendingSuggestions,
		Suggestions:        value.Suggestions,
		LinkedContext:      value.LinkedContext,
		Providers:          providers,
	}, "", "  ")
	if err != nil {
		return err
	}
	return fsutil.WriteFile(filepath.Join(s.profile, "ai-settings.json"), append(data, '\n'))
}
