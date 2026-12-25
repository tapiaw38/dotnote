import type { FormatKind } from '../../editor/editor.types'

export type EditorFooterProps = {
  wordCount: number
  updatedAt: number
  lineNumbers: boolean
  saveStatus: 'saved' | 'saving' | 'failed'
}

export type EditorFooterEmits = {
  format: [kind: FormatKind]
  toggleLines: []
}
