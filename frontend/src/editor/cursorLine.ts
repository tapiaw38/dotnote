import { type EditorState } from '@codemirror/state'

export function lineBeforeCursor(state: EditorState) {
  const head = state.selection.main.head
  const line = state.doc.lineAt(head)
  return { line, before: state.sliceDoc(line.from, head), head }
}
