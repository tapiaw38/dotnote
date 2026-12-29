import type { EditorState } from '@codemirror/state'
import type { EditorCallbacks, EditorSession } from './editor.types'

export const selectedLines = ({ doc, selection }: EditorState) => {
  const { from, to } = selection.main
  const last = doc.lineAt(to)
  return [
    doc.lineAt(from).number,
    to > from && last.from === to ? last.number - 1 : last.number,
  ] as const
}

export function createLineLink(
  session: EditorSession,
  resolveNoteLink: EditorCallbacks['resolveNoteLink'],
) {
  return (from: number, to: number) => {
    const base =
      (session.activeId && resolveNoteLink?.(session.activeId)) ||
      `[Note](dotnote:${session.activeId ?? ''})`
    const fragment = from === to ? `#L${from}` : `#L${from}-L${to}`
    return `${base.slice(0, -1)}${fragment})`
  }
}
