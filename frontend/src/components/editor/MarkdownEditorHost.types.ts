import type { FormatKind } from '../../editor/editor.types'

export type MarkdownEditorHostExpose = {
  focus: () => void
  format: (kind: FormatKind) => void
}
