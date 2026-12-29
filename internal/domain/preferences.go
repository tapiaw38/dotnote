package domain

import (
	"regexp"
	"strings"
)

const (
	NoteOrderTitleAsc    NoteOrder = "title-asc"
	NoteOrderTitleDesc   NoteOrder = "title-desc"
	NoteOrderCreatedDesc NoteOrder = "created-desc"
	NoteOrderCreatedAsc  NoteOrder = "created-asc"
	NoteOrderUpdatedDesc NoteOrder = "updated-desc"
	NoteOrderUpdatedAsc  NoteOrder = "updated-asc"
	NoteOrderManual      NoteOrder = "manual"

	WrapModeOff            WrapMode = "off"
	WrapModeAll            WrapMode = "all"
	WrapModeProse          WrapMode = "prose"
	WrapModeUnwrapAtCursor WrapMode = "unwrap-at-cursor"

	CursorStyleBar   CursorStyle = "bar"
	CursorStyleBlock CursorStyle = "block"

	PDFPageSizeA4     PDFPageSize = "A4"
	PDFPageSizeLetter PDFPageSize = "Letter"
)

var weightPattern = regexp.MustCompile(`^(?:normal|bold|[1-9][0-9]{0,2}|1000)$`)

type (
	NoteOrder   string
	WrapMode    string
	CursorStyle string
	PDFPageSize string

	WorkspaceSettings struct {
		Order                  NoteOrder
		FontSize               int
		PreviewFontSize        int
		FontFamily             string
		FontWeight             string
		LineHeight             float64
		Spellcheck             bool
		Wrap                   bool
		HighlightActiveLine    bool
		CursorScrollMargin     int
		CursorStyle            CursorStyle
		StatusBars             bool
		DefaultNotebook        *string
		Shortcuts              map[string]ShortcutBinding
		WrapMode               WrapMode
		VimMode                bool
		VimRelativeLineNumbers bool
		VimSystemClipboard     bool
		VimMappings            string
		PDFPageSize            PDFPageSize
		InlineImageWidgets     bool
		HideTableToolbar       bool
		HideAgentChanges       bool
	}
)

func (o NoteOrder) Valid() bool {
	switch o {
	case NoteOrderTitleAsc, NoteOrderTitleDesc, NoteOrderCreatedDesc, NoteOrderCreatedAsc, NoteOrderUpdatedDesc, NoteOrderUpdatedAsc, NoteOrderManual:
		return true
	}
	return false
}

func (m WrapMode) Valid() bool {
	switch m {
	case WrapModeOff, WrapModeAll, WrapModeProse, WrapModeUnwrapAtCursor:
		return true
	}
	return false
}

func (c CursorStyle) Valid() bool {
	return c == CursorStyleBar || c == CursorStyleBlock
}

func (p PDFPageSize) Valid() bool {
	return p == PDFPageSizeA4 || p == PDFPageSizeLetter
}

func NewWorkspaceSettings() WorkspaceSettings {
	return WorkspaceSettings{
		Order:              NoteOrderUpdatedDesc,
		FontSize:           13,
		PreviewFontSize:    15,
		FontFamily:         defaultFontFamily,
		FontWeight:         "normal",
		LineHeight:         1.5,
		Spellcheck:         true,
		Wrap:               true,
		InlineImageWidgets: true,
		VimSystemClipboard: true,
		Shortcuts:          defaultShortcutBindings(),
	}
}

func (s *WorkspaceSettings) Normalize() {
	s.NormalizeWithLegacyFont("")
}

func (s *WorkspaceSettings) NormalizeWithLegacyFont(legacyFont string) {
	defaults := NewWorkspaceSettings()
	if !s.Order.Valid() {
		s.Order = defaults.Order
	}
	if s.FontSize < 11 || s.FontSize > 24 {
		s.FontSize = defaults.FontSize
	}
	if s.PreviewFontSize < 11 || s.PreviewFontSize > 24 {
		s.PreviewFontSize = defaults.PreviewFontSize
	}
	if validFontFamily(s.FontFamily) && strings.TrimSpace(s.FontFamily) != "" {
		s.FontFamily = strings.TrimSpace(s.FontFamily)
	} else {
		switch legacyFont {
		case "sans":
			s.FontFamily = "Arial, Liberation Sans, sans-serif"
		case "serif":
			s.FontFamily = "Georgia, Times New Roman, serif"
		default:
			s.FontFamily = defaults.FontFamily
		}
	}
	if !weightPattern.MatchString(s.FontWeight) {
		s.FontWeight = defaults.FontWeight
	}
	if s.LineHeight < 0.8 || s.LineHeight > 3 {
		s.LineHeight = defaults.LineHeight
	}
	if s.CursorScrollMargin < 0 || s.CursorScrollMargin > 9999 {
		s.CursorScrollMargin = 0
	}
	if !s.CursorStyle.Valid() {
		s.CursorStyle = ""
	}
	if s.DefaultNotebook != nil && len(*s.DefaultNotebook) > 128 {
		s.DefaultNotebook = nil
	}
	if s.WrapMode.Valid() {
		s.Wrap = s.WrapMode != WrapModeOff
	} else {
		s.WrapMode = ""
	}
	if len(s.VimMappings) > 16384 {
		s.VimMappings = ""
	}
	if !s.PDFPageSize.Valid() {
		s.PDFPageSize = ""
	}
	s.Shortcuts = normalizeShortcutMap(s.Shortcuts)
}
