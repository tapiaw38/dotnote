package profiledata

import (
	"dotnote/internal/domain"
	"dotnote/internal/platform/utils"
)

type (
	OnboardingOutputData struct {
		Hidden    bool     `json:"hidden"`
		Completed []string `json:"completed"`
	}

	ShortcutBindingOutputData struct {
		Context string `json:"context"`
		Keys    string `json:"keys"`
	}

	WorkspaceSettingsOutputData struct {
		Order                  string                               `json:"order"`
		FontSize               int                                  `json:"fontSize"`
		PreviewFontSize        int                                  `json:"previewFontSize"`
		FontFamily             string                               `json:"fontFamily"`
		FontWeight             string                               `json:"fontWeight"`
		LineHeight             float64                              `json:"lineHeight"`
		Spellcheck             bool                                 `json:"spellcheck"`
		Wrap                   bool                                 `json:"wrap"`
		HighlightActiveLine    bool                                 `json:"highlightActiveLine"`
		CursorScrollMargin     int                                  `json:"cursorScrollMargin,omitempty"`
		CursorStyle            string                               `json:"cursorStyle,omitempty"`
		StatusBars             bool                                 `json:"statusBars"`
		DefaultNotebook        *string                              `json:"defaultNotebook"`
		Shortcuts              map[string]ShortcutBindingOutputData `json:"shortcuts"`
		WrapMode               string                               `json:"wrapMode,omitempty"`
		VimMode                bool                                 `json:"vimMode,omitempty"`
		VimRelativeLineNumbers bool                                 `json:"vimRelativeLineNumbers,omitempty"`
		VimSystemClipboard     bool                                 `json:"vimSystemClipboard"`
		VimMappings            string                               `json:"vimMappings,omitempty"`
		PDFPageSize            string                               `json:"pdfPageSize,omitempty"`
		InlineImageWidgets     bool                                 `json:"inlineImageWidgets"`
		HideTableToolbar       bool                                 `json:"hideTableToolbar,omitempty"`
		HideAgentChanges       bool                                 `json:"hideAgentChanges,omitempty"`
	}
)

func toWorkspaceSettingsOutputData(settings domain.WorkspaceSettings) WorkspaceSettingsOutputData {
	shortcuts := make(map[string]ShortcutBindingOutputData, len(settings.Shortcuts))
	for name, binding := range settings.Shortcuts {
		shortcuts[name] = ShortcutBindingOutputData{
			Context: string(binding.Context),
			Keys:    binding.Keys,
		}
	}
	return WorkspaceSettingsOutputData{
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
		VimSystemClipboard:     settings.VimSystemClipboard,
		VimMappings:            settings.VimMappings,
		PDFPageSize:            string(settings.PDFPageSize),
		InlineImageWidgets:     settings.InlineImageWidgets,
		HideTableToolbar:       settings.HideTableToolbar,
		HideAgentChanges:       settings.HideAgentChanges,
	}
}
