package profilefiles

import (
	"encoding/json"
	"errors"

	"dotnote/internal/domain"
	"dotnote/internal/platform/utils"
)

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
