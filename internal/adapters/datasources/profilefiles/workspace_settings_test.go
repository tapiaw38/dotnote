package profilefiles_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"dotnote/internal/adapters/datasources/profilefiles"
	"dotnote/internal/domain"
)

type settingsGolden struct {
	Normalize []struct {
		Name   string          `json:"name"`
		Input  json.RawMessage `json:"input"`
		Result json.RawMessage `json:"result"`
	} `json:"normalize"`
	Update []struct {
		Name     string          `json:"name"`
		Previous json.RawMessage `json:"previous"`
		Patch    json.RawMessage `json:"patch"`
		Result   json.RawMessage `json:"result"`
		Error    string          `json:"error"`
	} `json:"update"`
}

func TestWorkspaceSettingsGolden(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "testdata", "golden", "workspace-settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	var golden settingsGolden
	if err := json.Unmarshal(data, &golden); err != nil {
		t.Fatal(err)
	}
	for _, tc := range golden.Normalize {
		t.Run("normalize/"+tc.Name, func(t *testing.T) {
			got, err := profilefiles.MarshalWorkspaceSettings(profilefiles.DecodeWorkspaceSettings(tc.Input))
			if err != nil {
				t.Fatal(err)
			}
			if !jsonEqual(got, tc.Result) {
				t.Fatalf("got %s, want %s", got, tc.Result)
			}
		})
	}
	for _, tc := range golden.Update {
		t.Run("update/"+tc.Name, func(t *testing.T) {
			var patch map[string]json.RawMessage
			if len(tc.Patch) > 0 && tc.Patch[0] == '{' {
				if err := json.Unmarshal(tc.Patch, &patch); err != nil {
					t.Fatal(err)
				}
			}
			got, err := profilefiles.UpdateWorkspaceSettingsJSON(tc.Previous, patch)
			if tc.Error != "" {
				if err == nil || err.Error() != tc.Error {
					t.Fatalf("error=%v want %q", err, tc.Error)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			encoded, _ := profilefiles.MarshalWorkspaceSettings(got)
			if !jsonEqual(encoded, tc.Result) {
				t.Fatalf("got %s, want %s (previous=%s patch=%s)", encoded, tc.Result, tc.Previous, tc.Patch)
			}
		})
	}
}

func TestShortcutPersistenceLegacyAndRoundTrip(t *testing.T) {
	legacy := []byte(`{"shortcuts":{"newNote":"Ctrl+N","templates":"Ctrl+T","quick":"Ctrl+K","settings":"Ctrl+,","preview":"Ctrl+E","split":"Ctrl+P","sidebar":"Ctrl+/","focus":"Ctrl+Shift+D","search":"Ctrl+F"}}`)
	normalized := profilefiles.DecodeWorkspaceSettings(legacy)
	encoded, err := profilefiles.MarshalWorkspaceSettings(normalized)
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &raw); err != nil {
		t.Fatal(err)
	}
	var shortcuts map[string]json.RawMessage
	if err := json.Unmarshal(raw["shortcuts"], &shortcuts); err != nil {
		t.Fatal(err)
	}
	for key, value := range shortcuts {
		var legacyString string
		if err := json.Unmarshal(value, &legacyString); err != nil {
			t.Fatalf("default %s was not persisted as legacy string: %s", key, value)
		}
	}
	newFormat := []byte(`{"shortcuts":{"newNote":{"context":"global","keys":"Ctrl+N"},"templates":{"context":"global","keys":"Ctrl+T"},"quick":{"context":"global","keys":"Ctrl+K"},"settings":{"context":"global","keys":"Ctrl+,"},"preview":{"context":"editor","keys":"Ctrl+K P"},"split":{"context":"global","keys":"Ctrl+P"},"sidebar":{"context":"global","keys":"Ctrl+/"},"focus":{"context":"global","keys":"Ctrl+Shift+D"},"search":{"context":"global","keys":"Ctrl+F"}}}`)
	parsed := profilefiles.DecodeWorkspaceSettings(newFormat)
	if parsed.Shortcuts["preview"].Context != domain.ShortcutContextEditor || parsed.Shortcuts["preview"].Keys != "Ctrl+K P" {
		t.Fatalf("new format lost: %+v", parsed.Shortcuts["preview"])
	}
	encodedNew, err := profilefiles.MarshalWorkspaceSettings(parsed)
	if err != nil {
		t.Fatal(err)
	}
	var unmarshaled domain.WorkspaceSettings
	if err := profilefiles.UnmarshalWorkspaceSettings(encodedNew, &unmarshaled); err != nil {
		t.Fatalf("cannot unmarshal mixed shortcut formats: %v", err)
	}
	if unmarshaled.Shortcuts["newNote"].Keys != "Ctrl+N" || unmarshaled.Shortcuts["preview"].Context != domain.ShortcutContextEditor {
		t.Fatalf("unmarshal lost bindings: %+v", unmarshaled.Shortcuts)
	}
}

func jsonEqual(a, b []byte) bool {
	var x, y any
	if json.Unmarshal(a, &x) != nil || json.Unmarshal(b, &y) != nil {
		return false
	}
	aa, _ := json.Marshal(x)
	bb, _ := json.Marshal(y)
	return string(aa) == string(bb)
}
