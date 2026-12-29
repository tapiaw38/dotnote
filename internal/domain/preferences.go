package domain

import (
	"maps"
	"regexp"
	"slices"
	"strings"
)

const (
	defaultFontFamily = "SFMono-Regular, Consolas, Liberation Mono, Menlo, Courier, monospace"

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

	ShortcutContextGlobal   ShortcutContext = "global"
	ShortcutContextEditor   ShortcutContext = "editor"
	ShortcutContextNoteList ShortcutContext = "noteList"
)

var (
	shortcutDefaults  = map[string]string{"newNote": "Ctrl+N", "templates": "Ctrl+T", "quick": "Ctrl+K", "settings": "Ctrl+,", "preview": "Ctrl+E", "split": "Ctrl+P", "sidebar": "Ctrl+/", "focus": "Ctrl+Shift+D", "search": "Ctrl+F", "selectNextOccurrence": "Ctrl+Shift+J", "selectAllOccurrences": "Ctrl+Shift+L", "reviewProposals": "Ctrl+Shift+A"}
	optionalShortcuts = map[string]bool{"selectNextOccurrence": true, "selectAllOccurrences": true, "reviewProposals": true}
	editorShortcuts   = map[string]bool{"selectNextOccurrence": true, "selectAllOccurrences": true}
	shortcutPattern   = regexp.MustCompile(`(?i)^ctrl\s*\+\s*(?:(shift)\s*\+\s*)?([a-z,/])$`)
	weightPattern     = regexp.MustCompile(`^(?:normal|bold|[1-9][0-9]{0,2}|1000)$`)
	familyControl     = regexp.MustCompile(`[\x00-\x1f\x7f]`)
	reservedShortcuts = map[string]bool{"Ctrl+A": true, "Ctrl+B": true, "Ctrl+C": true, "Ctrl+I": true, "Ctrl+V": true, "Ctrl+X": true, "Ctrl+Y": true, "Ctrl+Z": true, "Ctrl+Shift+Z": true, "Ctrl+Q": true, "Ctrl+W": true}
)

type (
	NoteOrder       string
	WrapMode        string
	CursorStyle     string
	PDFPageSize     string
	ShortcutContext string

	Optional[T any] struct {
		Set   bool
		Value *T
	}

	ShortcutBinding struct {
		Context ShortcutContext
		Keys    string
	}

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

	WorkspaceSettingsPatch struct {
		Order                  Optional[NoteOrder]
		FontSize               Optional[int]
		PreviewFontSize        Optional[int]
		FontFamily             Optional[string]
		FontWeight             Optional[string]
		LineHeight             Optional[float64]
		Spellcheck             Optional[bool]
		Wrap                   Optional[bool]
		HighlightActiveLine    Optional[bool]
		CursorScrollMargin     Optional[int]
		CursorStyle            Optional[CursorStyle]
		StatusBars             Optional[bool]
		DefaultNotebook        Optional[string]
		Shortcuts              Optional[map[string]ShortcutBinding]
		WrapMode               Optional[WrapMode]
		VimMode                Optional[bool]
		VimRelativeLineNumbers Optional[bool]
		VimSystemClipboard     Optional[bool]
		VimMappings            Optional[string]
		PDFPageSize            Optional[PDFPageSize]
		InlineImageWidgets     Optional[bool]
		HideTableToolbar       Optional[bool]
		HideAgentChanges       Optional[bool]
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

func (c ShortcutContext) Valid() bool {
	return c == ShortcutContextGlobal || c == ShortcutContextEditor || c == ShortcutContextNoteList
}

func (b ShortcutBinding) Normalize() (ShortcutBinding, bool) {
	ctx := b.Context
	if ctx == "" {
		ctx = ShortcutContextGlobal
	}
	if !ctx.Valid() {
		return ShortcutBinding{}, false
	}
	if strings.TrimSpace(b.Keys) == "" {
		return ShortcutBinding{Context: ctx}, true
	}
	normalizedKeys := b.Keys
	for strings.Contains(normalizedKeys, " +") || strings.Contains(normalizedKeys, "+ ") {
		normalizedKeys = strings.ReplaceAll(normalizedKeys, " +", "+")
		normalizedKeys = strings.ReplaceAll(normalizedKeys, "+ ", "+")
	}
	parts := strings.Fields(normalizedKeys)
	if len(parts) == 0 || len(parts) > 3 {
		return ShortcutBinding{}, false
	}
	normalized := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		value := normalizeSingleShortcut(part)
		if value == "" && len(part) == 1 && strings.ContainsRune("ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz/,", rune(part[0])) {
			value = strings.ToUpper(part)
		}
		if value == "" {
			return ShortcutBinding{}, false
		}
		normalized = append(normalized, value)
	}
	return ShortcutBinding{Context: ctx, Keys: strings.Join(normalized, " ")}, true
}

func (b ShortcutBinding) CompactGlobalSingle() (string, bool) {
	normalized, ok := b.Normalize()
	if !ok || normalized.Context != ShortcutContextGlobal {
		return "", false
	}
	collapsed := strings.ReplaceAll(strings.ReplaceAll(normalized.Keys, " +", "+"), "+ ", "+")
	if len(strings.Fields(collapsed)) != 1 {
		return "", false
	}
	return normalized.Keys, true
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

func (s *WorkspaceSettings) ApplyPatch(patch WorkspaceSettingsPatch) error {
	if patch.FontFamily.Set {
		if patch.FontFamily.Value == nil || !validFontFamily(*patch.FontFamily.Value) {
			return ErrInvalidFontFamily
		}
		s.FontFamily = *patch.FontFamily.Value
	}
	if patch.Shortcuts.Set {
		if patch.Shortcuts.Value == nil {
			return ErrInvalidShortcuts
		}
		validated, ok := validateShortcutMap(*patch.Shortcuts.Value, IsOptionalShortcut)
		if !ok {
			return ErrInvalidShortcuts
		}
		s.Shortcuts = validated
	}
	if patch.PDFPageSize.Set {
		if patch.PDFPageSize.Value == nil || !patch.PDFPageSize.Value.Valid() {
			return ErrInvalidPageSize
		}
		s.PDFPageSize = *patch.PDFPageSize.Value
	}
	if patch.VimMappings.Set {
		if patch.VimMappings.Value == nil || len(*patch.VimMappings.Value) > 16384 {
			return ErrVimMappingsTooLong
		}
		s.VimMappings = *patch.VimMappings.Value
	}
	if patch.WrapMode.Set {
		if patch.WrapMode.Value == nil || !patch.WrapMode.Value.Valid() {
			return ErrInvalidWrapMode
		}
		s.WrapMode = *patch.WrapMode.Value
	}
	if patch.Wrap.Set {
		if patch.Wrap.Value == nil {
			return ErrInvalidPreferences
		}
		s.Wrap = *patch.Wrap.Value
	}
	if patch.Order.Set && patch.Order.Value != nil {
		s.Order = *patch.Order.Value
	}
	if patch.FontSize.Set && patch.FontSize.Value != nil {
		s.FontSize = *patch.FontSize.Value
	}
	if patch.PreviewFontSize.Set && patch.PreviewFontSize.Value != nil {
		s.PreviewFontSize = *patch.PreviewFontSize.Value
	}
	if patch.FontWeight.Set && patch.FontWeight.Value != nil {
		s.FontWeight = *patch.FontWeight.Value
	}
	if patch.LineHeight.Set && patch.LineHeight.Value != nil {
		s.LineHeight = *patch.LineHeight.Value
	}
	if patch.Spellcheck.Set && patch.Spellcheck.Value != nil {
		s.Spellcheck = *patch.Spellcheck.Value
	}
	if patch.HighlightActiveLine.Set && patch.HighlightActiveLine.Value != nil {
		s.HighlightActiveLine = *patch.HighlightActiveLine.Value
	}
	if patch.CursorScrollMargin.Set && patch.CursorScrollMargin.Value != nil {
		s.CursorScrollMargin = *patch.CursorScrollMargin.Value
	}
	if patch.CursorStyle.Set && patch.CursorStyle.Value != nil {
		s.CursorStyle = *patch.CursorStyle.Value
	}
	if patch.StatusBars.Set && patch.StatusBars.Value != nil {
		s.StatusBars = *patch.StatusBars.Value
	}
	if patch.DefaultNotebook.Set {
		s.DefaultNotebook = cloneValue(patch.DefaultNotebook.Value)
	}
	if patch.VimMode.Set && patch.VimMode.Value != nil {
		s.VimMode = *patch.VimMode.Value
	}
	if patch.VimRelativeLineNumbers.Set && patch.VimRelativeLineNumbers.Value != nil {
		s.VimRelativeLineNumbers = *patch.VimRelativeLineNumbers.Value
	}
	if patch.VimSystemClipboard.Set && patch.VimSystemClipboard.Value != nil {
		s.VimSystemClipboard = *patch.VimSystemClipboard.Value
	}
	if patch.InlineImageWidgets.Set && patch.InlineImageWidgets.Value != nil {
		s.InlineImageWidgets = *patch.InlineImageWidgets.Value
	}
	if patch.HideTableToolbar.Set && patch.HideTableToolbar.Value != nil {
		s.HideTableToolbar = *patch.HideTableToolbar.Value
	}
	if patch.HideAgentChanges.Set && patch.HideAgentChanges.Value != nil {
		s.HideAgentChanges = *patch.HideAgentChanges.Value
	}
	s.Normalize()
	return nil
}

func defaultShortcutBindings() map[string]ShortcutBinding {
	shortcuts := make(map[string]ShortcutBinding, len(shortcutDefaults))
	for k := range shortcutDefaults {
		shortcuts[k] = defaultShortcutBinding(k)
	}
	return shortcuts
}

func defaultShortcutBinding(name string) ShortcutBinding {
	context := ShortcutContextGlobal
	if editorShortcuts[name] {
		context = ShortcutContextEditor
	}
	return ShortcutBinding{Context: context, Keys: normalizeSingleShortcut(shortcutDefaults[name])}
}

func IsOptionalShortcut(name string) bool { return optionalShortcuts[name] }

func anyShortcut(string) bool { return true }

func CompleteShortcuts(saved map[string]ShortcutBinding) map[string]ShortcutBinding {
	complete := maps.Clone(saved)
	for _, name := range slices.Sorted(maps.Keys(shortcutDefaults)) {
		if _, exists := saved[name]; exists {
			continue
		}
		binding := defaultShortcutBinding(name)
		if shortcutTaken(saved, binding.Keys) {
			binding.Keys = ""
		}
		complete[name] = binding
	}
	return complete
}

func shortcutTaken(bindings map[string]ShortcutBinding, keys string) bool {
	for _, binding := range bindings {
		normalized, ok := binding.Normalize()
		if ok && (normalized.Keys == keys || strings.HasPrefix(normalized.Keys, keys+" ")) {
			return true
		}
	}
	return false
}

func validateShortcutMap(candidate map[string]ShortcutBinding, mayBeEmpty func(string) bool) (map[string]ShortcutBinding, bool) {
	if len(candidate) == 0 {
		return nil, false
	}
	names := slices.Sorted(maps.Keys(shortcutDefaults))
	next := make(map[string]ShortcutBinding, len(names))
	seen := make(map[string]bool, len(names))
	for _, key := range names {
		raw, exists := candidate[key]
		if !exists {
			return nil, false
		}
		binding, ok := raw.Normalize()
		if !ok || (binding.Keys == "" && !mayBeEmpty(key)) {
			return nil, false
		}
		conflict := string(binding.Context) + "|" + binding.Keys
		if binding.Keys != "" && seen[conflict] {
			return nil, false
		}
		seen[conflict] = true
		next[key] = binding
	}
	return next, true
}

func normalizeShortcutMap(candidate map[string]ShortcutBinding) map[string]ShortcutBinding {
	if len(candidate) == 0 {
		return defaultShortcutBindings()
	}
	validated, ok := validateShortcutMap(CompleteShortcuts(candidate), anyShortcut)
	if !ok {
		return defaultShortcutBindings()
	}
	return validated
}

func normalizeSingleShortcut(value string) string {
	m := shortcutPattern.FindStringSubmatch(strings.TrimSpace(value))
	if m == nil {
		return ""
	}
	key := strings.ToUpper(m[2])
	if m[1] != "" && (len(key) != 1 || key < "A" || key > "Z") {
		return ""
	}
	normalized := "Ctrl+"
	if m[1] != "" {
		normalized += "Shift+"
	}
	normalized += key
	if reservedShortcuts[normalized] {
		return ""
	}
	return normalized
}

func validFontFamily(value string) bool {
	if len(value) > 256 || familyControl.MatchString(value) {
		return false
	}
	value = strings.TrimSpace(value)
	if value == "" {
		return true
	}
	var parts []string
	start := 0
	quote := byte(0)
	for i := 0; i < len(value); i++ {
		c := value[i]
		if quote != 0 {
			if c == quote {
				quote = 0
			}
			continue
		}
		if c == '\'' || c == '"' {
			quote = c
		} else if c == ',' {
			parts = append(parts, value[start:i])
			start = i + 1
		}
	}
	parts = append(parts, value[start:])
	for _, part := range parts {
		if strings.TrimSpace(part) == "" {
			return false
		}
	}
	return true
}
