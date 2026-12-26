export type WrapMode = 'off' | 'all' | 'prose' | 'unwrap-at-cursor'

export type ShortcutContext = 'global' | 'editor' | 'noteList'

export type ShortcutBinding = {
  context: ShortcutContext
  keys: string
}

export type EditorSettings = {
  fontSize: number
  previewFontSize: number
  fontFamily: string
  fontWeight: string
  lineHeight: number
  wrap: boolean
  wrapMode: WrapMode
  vimMode: boolean
  vimRelativeLineNumbers: boolean
  vimSystemClipboard: boolean
  vimMappings: string
  pdfPageSize: 'A4' | 'Letter'
  spellcheck: boolean
  highlightActiveLine: boolean
  cursorScrollMargin: number
  cursorStyle: 'bar' | 'block'
  statusBars: boolean
  inlineImageWidgets: boolean
  hideTableToolbar: boolean
  hideAgentChanges: boolean
}
