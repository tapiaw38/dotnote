package aisettings

import (
	"dotnote/internal/domain"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var legacyCustomID = regexp.MustCompile(`^custom-[A-Za-z0-9-]{1,64}$`)
var legacyModel = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._:/@-]{0,127}$`)

type legacyFile struct {
	Active      string `json:"active"`
	Suggestions bool   `json:"suggestions"`
	Connections map[string]struct {
		Model     string `json:"model"`
		FastModel string `json:"fastModel"`
	} `json:"connections"`
	Custom map[string]struct {
		Name string `json:"name"`
		URL  string `json:"url"`
		Auth string `json:"auth"`
	} `json:"custom"`
}

func (s *Store) importLegacy() (domain.AIConfig, error) {
	data, err := os.ReadFile(filepath.Join(s.profile, "ai-providers.json"))
	if err != nil {
		return domain.AIConfig{}, nil
	}
	var old legacyFile
	if json.Unmarshal(data, &old) != nil {
		return domain.AIConfig{}, nil
	}
	var cfg domain.AIConfig
	builtin := map[string]string{"anthropic": "Anthropic (Claude)", "openai": "OpenAI (ChatGPT)"}
	for _, id := range []string{"anthropic", "openai"} {
		if c, ok := old.Connections[id]; ok && legacyModel.MatchString(c.Model) {
			cfg.Providers = append(cfg.Providers, domain.AIProvider{ID: id, Name: builtin[id], Model: c.Model, FastModel: fastOr(c.FastModel, c.Model)})
		}
	}
	for id, c := range old.Custom {
		conn, ok := old.Connections[id]
		name := strings.TrimSpace(c.Name)
		if !legacyCustomID.MatchString(id) || !ok || !legacyModel.MatchString(conn.Model) || name == "" || len(name) > 80 || c.URL == "" {
			continue
		}
		auth := "bearer"
		if c.Auth == "api-key" {
			auth = "api-key"
		}
		cfg.Providers = append(cfg.Providers, domain.AIProvider{ID: id, Name: name, URL: c.URL, Auth: auth, Custom: true, Model: conn.Model, FastModel: fastOr(conn.FastModel, conn.Model)})
	}
	if len(cfg.Providers) == 0 {
		return domain.AIConfig{}, nil
	}
	for _, p := range cfg.Providers {
		if p.ID == old.Active {
			cfg.Pending, cfg.PendingSuggestions = old.Active, old.Suggestions
		}
	}
	if err := s.Save(cfg); err != nil {
		return cfg, nil
	}
	return cfg, nil
}

func fastOr(fast, model string) string {
	if legacyModel.MatchString(fast) {
		return fast
	}
	return model
}
