package domain_test

import (
	"errors"
	"strings"
	"testing"

	"dotnote/internal/domain"
)

func TestWorkspaceSettingsApplyPatchAndNormalize(t *testing.T) {
	settings := domain.NewWorkspaceSettings()
	if !settings.VimSystemClipboard || !settings.InlineImageWidgets || settings.HideTableToolbar || settings.HideAgentChanges {
		t.Fatalf("unexpected defaults: %+v", settings)
	}
	badFont := "bad,"
	if err := settings.ApplyPatch(domain.WorkspaceSettingsPatch{FontFamily: domain.Optional[string]{Set: true, Value: &badFont}}); !errors.Is(err, domain.ErrInvalidFontFamily) {
		t.Fatalf("expected invalid font error, got %v", err)
	}
	tooLong := strings.Repeat("x", 16385)
	if err := settings.ApplyPatch(domain.WorkspaceSettingsPatch{VimMappings: domain.Optional[string]{Set: true, Value: &tooLong}}); !errors.Is(err, domain.ErrVimMappingsTooLong) {
		t.Fatalf("expected vim mappings error, got %v", err)
	}
	prose := domain.WrapModeProse
	vim := true
	if err := settings.ApplyPatch(domain.WorkspaceSettingsPatch{
		WrapMode: domain.Optional[domain.WrapMode]{Set: true, Value: &prose},
		VimMode:  domain.Optional[bool]{Set: true, Value: &vim},
	}); err != nil || settings.WrapMode != domain.WrapModeProse || !settings.Wrap || !settings.VimMode {
		t.Fatalf("unexpected patched settings: %+v err=%v", settings, err)
	}
	off := domain.WrapModeOff
	if err := settings.ApplyPatch(domain.WorkspaceSettingsPatch{WrapMode: domain.Optional[domain.WrapMode]{Set: true, Value: &off}}); err != nil || settings.Wrap {
		t.Fatalf("wrap off failed: %+v err=%v", settings, err)
	}
}

func TestLocalAPISettingsPortValidation(t *testing.T) {
	if (domain.LocalAPISettings{Port: 80}).ValidPort() {
		t.Fatal("privileged port accepted")
	}
	if !(domain.LocalAPISettings{Port: domain.DefaultLocalAPIPort}).ValidPort() {
		t.Fatal("default port rejected")
	}
}

func legacyShortcuts(overrides map[string]string) map[string]domain.ShortcutBinding {
	keys := map[string]string{"newNote": "Ctrl+N", "templates": "Ctrl+T", "quick": "Ctrl+K", "settings": "Ctrl+,", "preview": "Ctrl+E", "split": "Ctrl+P", "sidebar": "Ctrl+/", "focus": "Ctrl+Shift+D", "search": "Ctrl+F"}
	for name, value := range overrides {
		keys[name] = value
	}
	bindings := map[string]domain.ShortcutBinding{}
	for name, value := range keys {
		bindings[name] = domain.ShortcutBinding{Context: domain.ShortcutContextGlobal, Keys: value}
	}
	return bindings
}

func TestMissingShortcutsAreCompletedWithoutResetting(t *testing.T) {
	tests := map[string]struct {
		saved     map[string]string
		next, all string
	}{
		"when the defaults are free":         {saved: map[string]string{"newNote": "Ctrl+G"}, next: "Ctrl+Shift+J", all: "Ctrl+Shift+L"},
		"when a command uses one":            {saved: map[string]string{"newNote": "Ctrl+Shift+J"}, next: "", all: "Ctrl+Shift+L"},
		"when commands use both":             {saved: map[string]string{"newNote": "Ctrl+Shift+J", "quick": "Ctrl+Shift+L"}},
		"when a sequence starts with one":    {saved: map[string]string{"quick": "Ctrl+Shift+L P"}, next: "Ctrl+Shift+J"},
		"when a sequence only ends with one": {saved: map[string]string{"quick": "Ctrl+K Ctrl+Shift+L"}, next: "Ctrl+Shift+J", all: "Ctrl+Shift+L"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			settings := domain.NewWorkspaceSettings()
			saved := legacyShortcuts(tc.saved)
			settings.Shortcuts = saved
			settings.Normalize()
			for command, binding := range saved {
				if settings.Shortcuts[command].Keys != binding.Keys {
					t.Fatalf("%s was changed to %q", command, settings.Shortcuts[command].Keys)
				}
			}
			next, all := settings.Shortcuts["selectNextOccurrence"], settings.Shortcuts["selectAllOccurrences"]
			if next.Keys != tc.next || all.Keys != tc.all || next.Context != domain.ShortcutContextEditor {
				t.Fatalf("next=%+v all=%+v", next, all)
			}
		})
	}
}

func TestProposalShortcutIsAddedOnlyWhenItsDefaultIsFree(t *testing.T) {
	tests := map[string]struct {
		saved map[string]string
		want  string
	}{
		"when the default is free":        {saved: map[string]string{"newNote": "Ctrl+G"}, want: "Ctrl+Shift+A"},
		"when a command uses it":          {saved: map[string]string{"newNote": "Ctrl+Shift+A"}},
		"when a sequence starts with it":  {saved: map[string]string{"quick": "Ctrl+Shift+A P"}},
		"when a sequence only ends on it": {saved: map[string]string{"quick": "Ctrl+K Ctrl+Shift+A"}, want: "Ctrl+Shift+A"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			settings := domain.NewWorkspaceSettings()
			saved := legacyShortcuts(tc.saved)
			settings.Shortcuts = saved
			settings.Normalize()
			for command, binding := range saved {
				if settings.Shortcuts[command].Keys != binding.Keys {
					t.Fatalf("%s was changed to %q", command, settings.Shortcuts[command].Keys)
				}
			}
			got := settings.Shortcuts["reviewProposals"]
			if got.Keys != tc.want || got.Context != domain.ShortcutContextGlobal {
				t.Fatalf("reviewProposals = %+v, want %q", got, tc.want)
			}
		})
	}
}

func TestOnlyOptionalShortcutsCanBeLeftEmpty(t *testing.T) {
	apply := func(command string) error {
		settings := domain.NewWorkspaceSettings()
		next := domain.NewWorkspaceSettings().Shortcuts
		next[command] = domain.ShortcutBinding{Context: domain.ShortcutContextEditor}
		return settings.ApplyPatch(domain.WorkspaceSettingsPatch{Shortcuts: domain.Optional[map[string]domain.ShortcutBinding]{Set: true, Value: &next}})
	}
	if err := apply("selectAllOccurrences"); err != nil {
		t.Fatalf("empty occurrence shortcut rejected: %v", err)
	}
	if err := apply("reviewProposals"); err != nil {
		t.Fatalf("empty proposal shortcut rejected: %v", err)
	}
	if err := apply("newNote"); !errors.Is(err, domain.ErrInvalidShortcuts) {
		t.Fatalf("empty shortcut accepted: %v", err)
	}
}
