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
