package domain

type (
	Optional[T any] struct {
		Set   bool
		Value *T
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
