package profilefiles

import (
	"encoding/json"
	"fmt"

	"dotnote/internal/domain"
	"dotnote/internal/platform/utils"
)

func UpdateWorkspaceSettingsJSON(previous []byte, patch map[string]json.RawMessage) (domain.WorkspaceSettings, error) {
	if patch == nil {
		return domain.WorkspaceSettings{}, domain.ErrInvalidPreferences
	}
	var current map[string]json.RawMessage
	if json.Unmarshal(previous, &current) != nil || current == nil {
		current = map[string]json.RawMessage{}
	}
	domainPatch := domain.WorkspaceSettingsPatch{}
	for key, value := range patch {
		if !json.Valid(value) {
			return domain.WorkspaceSettings{}, domain.ErrInvalidPreferences
		}
		switch key {
		case "fontFamily":
			family, ok := decodeString(value)
			if !ok {
				return domain.WorkspaceSettings{}, domain.ErrInvalidFontFamily
			}
			domainPatch.FontFamily = domain.Optional[string]{Set: true, Value: utils.Pointer(family)}
		case "shortcuts":
			var rawShortcuts map[string]json.RawMessage
			if json.Unmarshal(value, &rawShortcuts) != nil || rawShortcuts == nil {
				return domain.WorkspaceSettings{}, domain.ErrInvalidShortcuts
			}
			parsed := make(map[string]domain.ShortcutBinding, len(rawShortcuts))
			for name := range domain.NewWorkspaceSettings().Shortcuts {
				if _, sent := rawShortcuts[name]; !sent && domain.IsOptionalShortcut(name) {
					continue
				}
				binding, ok := decodeShortcutBinding(rawShortcuts[name])
				if !ok {
					return domain.WorkspaceSettings{}, domain.ErrInvalidShortcuts
				}
				parsed[name] = binding
			}
			parsed = domain.CompleteShortcuts(parsed)
			domainPatch.Shortcuts = domain.Optional[map[string]domain.ShortcutBinding]{Set: true, Value: &parsed}
		case "pdfPageSize":
			page, ok := decodeString(value)
			if !ok {
				return domain.WorkspaceSettings{}, domain.ErrInvalidPageSize
			}
			size := domain.PDFPageSize(page)
			domainPatch.PDFPageSize = domain.Optional[domain.PDFPageSize]{Set: true, Value: &size}
		case "vimMappings":
			mappings, ok := decodeString(value)
			if !ok {
				return domain.WorkspaceSettings{}, domain.ErrVimMappingsTooLong
			}
			domainPatch.VimMappings = domain.Optional[string]{Set: true, Value: utils.Pointer(mappings)}
		case "wrapMode":
			modeStr, ok := decodeString(value)
			if !ok {
				return domain.WorkspaceSettings{}, domain.ErrInvalidWrapMode
			}
			mode := domain.WrapMode(modeStr)
			domainPatch.WrapMode = domain.Optional[domain.WrapMode]{Set: true, Value: &mode}
		case "wrap":
			wrap, ok := decodeBool(value)
			if !ok {
				return domain.WorkspaceSettings{}, domain.ErrInvalidPreferences
			}
			domainPatch.Wrap = domain.Optional[bool]{Set: true, Value: utils.Pointer(wrap)}
		}
		current[key] = value
	}
	probe := domain.NewWorkspaceSettings()
	if err := probe.ApplyPatch(domainPatch); err != nil {
		return domain.WorkspaceSettings{}, err
	}
	if domainPatch.Shortcuts.Set && domainPatch.Shortcuts.Value != nil {
		encodedShortcuts := make(map[string]shortcutBindingJSON, len(*domainPatch.Shortcuts.Value))
		for name, binding := range *domainPatch.Shortcuts.Value {
			encodedShortcuts[name] = shortcutBindingJSON{Context: string(binding.Context), Keys: binding.Keys}
		}
		encoded, _ := json.Marshal(encodedShortcuts)
		current["shortcuts"] = encoded
	}
	encoded, err := json.Marshal(current)
	if err != nil {
		return domain.WorkspaceSettings{}, fmt.Errorf("encode preferences: %w", err)
	}
	return DecodeWorkspaceSettings(encoded), nil
}
