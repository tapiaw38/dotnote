package aisettings

import (
	"dotnote/internal/domain"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStoreIgnoresElectronFileAndPersistsNoCredentials(t *testing.T) {
	profile := t.TempDir()
	legacy := filepath.Join(profile, "ai-providers.json")
	original := []byte(`{"key":"electron-secret"}`)
	if err := os.WriteFile(legacy, original, 0600); err != nil {
		t.Fatal(err)
	}
	store := New(profile)
	state, err := store.Load()
	if err != nil || state.Active != "" {
		t.Fatalf("state=%+v err=%v", state, err)
	}
	config := domain.AIConfig{Active: "openai", Providers: []domain.AIProvider{{ID: "openai", Model: "gpt-model", FastModel: "fast-model", Configured: true}}}
	if err = store.Save(config); err != nil {
		t.Fatal(err)
	}
	saved, err := os.ReadFile(filepath.Join(profile, "ai-settings.json"))
	if err != nil || strings.Contains(string(saved), "secret") {
		t.Fatalf("settings=%s err=%v", saved, err)
	}
	after, err := os.ReadFile(legacy)
	if err != nil || string(after) != string(original) {
		t.Fatal("Electron provider file was changed")
	}
}

func TestStoreImportsElectronSettingsWithoutKeys(t *testing.T) {
	profile := t.TempDir()
	legacy := filepath.Join(profile, "ai-providers.json")
	original := []byte(`{"active":"custom-abc-1","suggestions":true,"connections":{"custom-abc-1":{"model":"fake-model","fastModel":"fake-fast","encryptedKey":"FAKE-CIPHERTEXT"},"openai":{"model":"gpt-x","fastModel":"gpt-y"}},"custom":{"custom-abc-1":{"name":"Azure OpenAI","url":"https://example.invalid/v1/chat/completions","auth":"api-key"}}}`)
	if err := os.WriteFile(legacy, original, 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := New(profile).Load()
	if err != nil || cfg.Pending != "custom-abc-1" || !cfg.PendingSuggestions || cfg.Active != "" || len(cfg.Providers) != 2 {
		t.Fatalf("cfg=%+v err=%v", cfg, err)
	}
	var custom domain.AIProvider
	for _, p := range cfg.Providers {
		if p.Configured {
			t.Fatal("imported provider must await its key")
		}
		if p.Custom {
			custom = p
		}
	}
	if custom.Name != "Azure OpenAI" || custom.Auth != "api-key" || custom.Model != "fake-model" || custom.FastModel != "fake-fast" || custom.URL == "" {
		t.Fatalf("custom=%+v", custom)
	}
	saved, err := os.ReadFile(filepath.Join(profile, "ai-settings.json"))
	if err != nil || strings.Contains(string(saved), "FAKE-CIPHERTEXT") || strings.Contains(string(saved), "encryptedKey") {
		t.Fatalf("settings leaked or missing: %s %v", saved, err)
	}
	after, _ := os.ReadFile(legacy)
	if string(after) != string(original) {
		t.Fatal("Electron provider file was changed")
	}
	if err = New(profile).Save(domain.AIConfig{}); err != nil {
		t.Fatal(err)
	}
	again, _ := New(profile).Load()
	if len(again.Providers) != 0 {
		t.Fatal("import ran twice")
	}
}

func TestStoreKeepsLinkedContextOffForExistingProfiles(t *testing.T) {
	cases := map[string]struct {
		file string
		want bool
	}{
		"profile from an earlier release": {file: `{"active":"openai","suggestions":true,"providers":[{"id":"openai","model":"m","fastModel":"f","configured":true}]}`},
		"explicit choice":                 {file: `{"active":"openai","suggestions":true,"linkedContext":true,"providers":[]}`, want: true},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			profile := t.TempDir()
			if err := os.WriteFile(filepath.Join(profile, "ai-settings.json"), []byte(tc.file), 0600); err != nil {
				t.Fatal(err)
			}
			store := New(profile)
			config, err := store.Load()
			if err != nil || !config.Suggestions || config.LinkedContext != tc.want {
				t.Fatalf("config=%+v err=%v", config, err)
			}
			if err = store.Save(config); err != nil {
				t.Fatal(err)
			}
			saved, err := os.ReadFile(filepath.Join(profile, "ai-settings.json"))
			if err != nil || strings.Contains(string(saved), "linkedContext") != tc.want {
				t.Fatalf("settings=%s err=%v", saved, err)
			}
		})
	}
}
