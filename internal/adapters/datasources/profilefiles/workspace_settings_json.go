package profilefiles

import (
	"encoding/json"
	"errors"
	"fmt"

	"dotnote/internal/domain"
	"dotnote/internal/platform/utils"
)

type workspaceSettingsJSON struct {
	Order                  string                     `json:"order"`
	FontSize               int                        `json:"fontSize"`
	PreviewFontSize        int                        `json:"previewFontSize"`
	FontFamily             string                     `json:"fontFamily"`
	FontWeight             string                     `json:"fontWeight"`
	LineHeight             float64                    `json:"lineHeight"`
	Spellcheck             bool                       `json:"spellcheck"`
	Wrap                   bool                       `json:"wrap"`
	HighlightActiveLine    bool                       `json:"highlightActiveLine"`
	CursorScrollMargin     int                        `json:"cursorScrollMargin,omitempty"`
	CursorStyle            string                     `json:"cursorStyle,omitempty"`
	StatusBars             bool                       `json:"statusBars"`
	DefaultNotebook        *string                    `json:"defaultNotebook"`
	Shortcuts              map[string]json.RawMessage `json:"shortcuts"`
	WrapMode               string                     `json:"wrapMode,omitempty"`
	VimMode                bool                       `json:"vimMode,omitempty"`
	VimRelativeLineNumbers bool                       `json:"vimRelativeLineNumbers,omitempty"`
	VimSystemClipboard     *bool                      `json:"vimSystemClipboard,omitempty"`
	VimMappings            string                     `json:"vimMappings,omitempty"`
	PDFPageSize            string                     `json:"pdfPageSize,omitempty"`
	InlineImageWidgets     bool                       `json:"inlineImageWidgets"`
	HideTableToolbar       bool                       `json:"hideTableToolbar,omitempty"`
	HideAgentChanges       bool                       `json:"hideAgentChanges,omitempty"`
}

type shortcutBindingJSON struct {
	Context string `json:"context"`
	Keys    string `json:"keys"`
}

func MarshalWorkspaceSettings(settings domain.WorkspaceSettings) ([]byte, error) {
	shortcuts := make(map[string]json.RawMessage, len(settings.Shortcuts))
	for key, binding := range settings.Shortcuts {
		if compact, ok := binding.CompactGlobalSingle(); ok {
			encoded, _ := json.Marshal(compact)
			shortcuts[key] = encoded
		} else {
			encoded, _ := json.Marshal(shortcutBindingJSON{Context: string(binding.Context), Keys: binding.Keys})
			shortcuts[key] = encoded
		}
	}
	var clipboard *bool
	if !settings.VimSystemClipboard {
		clipboard = utils.Pointer(false)
	}
	return json.Marshal(workspaceSettingsJSON{
		Order:                  string(settings.Order),
		FontSize:               settings.FontSize,
		PreviewFontSize:        settings.PreviewFontSize,
		FontFamily:             settings.FontFamily,
		FontWeight:             settings.FontWeight,
		LineHeight:             settings.LineHeight,
		Spellcheck:             settings.Spellcheck,
		Wrap:                   settings.Wrap,
		HighlightActiveLine:    settings.HighlightActiveLine,
		CursorScrollMargin:     settings.CursorScrollMargin,
		CursorStyle:            string(settings.CursorStyle),
		StatusBars:             settings.StatusBars,
		DefaultNotebook:        utils.ClonePointer(settings.DefaultNotebook),
		Shortcuts:              shortcuts,
		WrapMode:               string(settings.WrapMode),
		VimMode:                settings.VimMode,
		VimRelativeLineNumbers: settings.VimRelativeLineNumbers,
		VimSystemClipboard:     clipboard,
		VimMappings:            settings.VimMappings,
		PDFPageSize:            string(settings.PDFPageSize),
		InlineImageWidgets:     settings.InlineImageWidgets,
		HideTableToolbar:       settings.HideTableToolbar,
		HideAgentChanges:       settings.HideAgentChanges,
	})
}

func UnmarshalWorkspaceSettings(data []byte, target *domain.WorkspaceSettings) error {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	shortcutRaw, hasShortcuts := raw["shortcuts"]
	delete(raw, "shortcuts")
	rest, err := json.Marshal(raw)
	if err != nil {
		return err
	}
	var aux workspaceSettingsJSON
	if err := json.Unmarshal(rest, &aux); err != nil {
		return err
	}
	parsed := domain.WorkspaceSettings{
		Order:                  domain.NoteOrder(aux.Order),
		FontSize:               aux.FontSize,
		PreviewFontSize:        aux.PreviewFontSize,
		FontFamily:             aux.FontFamily,
		FontWeight:             aux.FontWeight,
		LineHeight:             aux.LineHeight,
		Spellcheck:             aux.Spellcheck,
		Wrap:                   aux.Wrap,
		HighlightActiveLine:    aux.HighlightActiveLine,
		CursorScrollMargin:     aux.CursorScrollMargin,
		CursorStyle:            domain.CursorStyle(aux.CursorStyle),
		StatusBars:             aux.StatusBars,
		DefaultNotebook:        utils.ClonePointer(aux.DefaultNotebook),
		WrapMode:               domain.WrapMode(aux.WrapMode),
		VimMode:                aux.VimMode,
		VimRelativeLineNumbers: aux.VimRelativeLineNumbers,
		VimSystemClipboard:     true,
		VimMappings:            aux.VimMappings,
		PDFPageSize:            domain.PDFPageSize(aux.PDFPageSize),
		InlineImageWidgets:     aux.InlineImageWidgets,
		HideTableToolbar:       aux.HideTableToolbar,
		HideAgentChanges:       aux.HideAgentChanges,
	}
	if v, ok := decodeBool(raw["vimSystemClipboard"]); ok {
		parsed.VimSystemClipboard = v
	}
	if hasShortcuts {
		var loaded map[string]json.RawMessage
		if err := json.Unmarshal(shortcutRaw, &loaded); err != nil {
			return err
		}
		parsed.Shortcuts = make(map[string]domain.ShortcutBinding, len(loaded))
		for key, value := range loaded {
			binding, ok := decodeShortcutBinding(value)
			if !ok {
				return errors.New("Invalid shortcut binding")
			}
			parsed.Shortcuts[key] = binding
		}
	}
	*target = parsed
	return nil
}

func DecodeWorkspaceSettings(raw []byte) domain.WorkspaceSettings {
	var input map[string]json.RawMessage
	if json.Unmarshal(raw, &input) != nil || input == nil {
		return domain.NewWorkspaceSettings()
	}
	candidate := domain.NewWorkspaceSettings()
	candidate.FontFamily = ""
	if v, ok := decodeString(input["order"]); ok {
		candidate.Order = domain.NoteOrder(v)
	}
	if v, ok := decodeInt(input["fontSize"]); ok {
		candidate.FontSize = v
	}
	if v, ok := decodeInt(input["previewFontSize"]); ok {
		candidate.PreviewFontSize = v
	}
	if v, ok := decodeString(input["fontFamily"]); ok {
		candidate.FontFamily = v
	}
	var legacyFont string
	if v, ok := decodeString(input["editorFontFamily"]); ok {
		legacyFont = v
	}
	if v, ok := decodeString(input["fontWeight"]); ok {
		candidate.FontWeight = v
	}
	if v, ok := decodeFloat(input["lineHeight"]); ok {
		candidate.LineHeight = v
	}
	if v, ok := decodeInt(input["cursorScrollMargin"]); ok {
		candidate.CursorScrollMargin = v
	}
	if v, ok := decodeString(input["cursorStyle"]); ok {
		candidate.CursorStyle = domain.CursorStyle(v)
	}
	if v, ok := decodeBool(input["spellcheck"]); ok {
		candidate.Spellcheck = v
	}
	if v, ok := decodeBool(input["wrap"]); ok {
		candidate.Wrap = v
	}
	if v, ok := decodeBool(input["highlightActiveLine"]); ok {
		candidate.HighlightActiveLine = v
	}
	if v, ok := decodeBool(input["statusBars"]); ok {
		candidate.StatusBars = v
	}
	if v, ok := decodeString(input["defaultNotebook"]); ok {
		candidate.DefaultNotebook = utils.Pointer(v)
	}
	if v, ok := decodeString(input["wrapMode"]); ok {
		candidate.WrapMode = domain.WrapMode(v)
	}
	if v, ok := decodeBool(input["vimMode"]); ok {
		candidate.VimMode = v
	}
	if v, ok := decodeBool(input["vimRelativeLineNumbers"]); ok {
		candidate.VimRelativeLineNumbers = v
	}
	if v, ok := decodeBool(input["vimSystemClipboard"]); ok {
		candidate.VimSystemClipboard = v
	}
	if v, ok := decodeString(input["vimMappings"]); ok {
		candidate.VimMappings = v
	}
	if v, ok := decodeBool(input["inlineImageWidgets"]); ok {
		candidate.InlineImageWidgets = v
	}
	if v, ok := decodeBool(input["hideTableToolbar"]); ok {
		candidate.HideTableToolbar = v
	}
	if v, ok := decodeBool(input["hideAgentChanges"]); ok {
		candidate.HideAgentChanges = v
	}
	if v, ok := decodeString(input["pdfPageSize"]); ok {
		candidate.PDFPageSize = domain.PDFPageSize(v)
	}
	var loaded map[string]json.RawMessage
	if decodeJSON(input["shortcuts"], &loaded) == nil && loaded != nil {
		parsedShortcuts := make(map[string]domain.ShortcutBinding, len(loaded))
		allDecoded := true
		for name := range domain.NewWorkspaceSettings().Shortcuts {
			if _, saved := loaded[name]; !saved {
				continue
			}
			binding, ok := decodeShortcutBinding(loaded[name])
			if !ok {
				allDecoded = false
				break
			}
			parsedShortcuts[name] = binding
		}
		if allDecoded {
			candidate.Shortcuts = parsedShortcuts
		}
	}
	candidate.NormalizeWithLegacyFont(legacyFont)
	return candidate
}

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

func decodeShortcutBinding(raw json.RawMessage) (domain.ShortcutBinding, bool) {
	if len(raw) == 0 {
		return domain.ShortcutBinding{}, false
	}
	var legacy string
	if json.Unmarshal(raw, &legacy) == nil {
		return (domain.ShortcutBinding{Context: domain.ShortcutContextGlobal, Keys: legacy}).Normalize()
	}
	var value shortcutBindingJSON
	if json.Unmarshal(raw, &value) != nil {
		return domain.ShortcutBinding{}, false
	}
	return (domain.ShortcutBinding{Context: domain.ShortcutContext(value.Context), Keys: value.Keys}).Normalize()
}

func decodeString(raw json.RawMessage) (string, bool) {
	var v string
	if len(raw) == 0 || json.Unmarshal(raw, &v) != nil {
		return "", false
	}
	return v, true
}

func decodeBool(raw json.RawMessage) (bool, bool) {
	var v bool
	if len(raw) == 0 || json.Unmarshal(raw, &v) != nil {
		return false, false
	}
	return v, true
}

func decodeInt(raw json.RawMessage) (int, bool) {
	var v int
	if len(raw) == 0 || json.Unmarshal(raw, &v) != nil {
		return 0, false
	}
	return v, true
}

func decodeFloat(raw json.RawMessage) (float64, bool) {
	var v float64
	if len(raw) == 0 || json.Unmarshal(raw, &v) != nil {
		return 0, false
	}
	return v, true
}

func decodeJSON(raw json.RawMessage, target any) error {
	if len(raw) == 0 {
		return errors.New("missing")
	}
	return json.Unmarshal(raw, target)
}
