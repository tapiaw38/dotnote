package profilefiles

import (
	"encoding/json"
	"errors"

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
