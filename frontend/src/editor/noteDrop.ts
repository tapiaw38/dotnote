import { EditorView } from '@codemirror/view'
import type { EditorCallbacks } from './editor.types'

export function noteDrop(resolveNoteLink: EditorCallbacks['resolveNoteLink']) {
  return EditorView.domEventHandlers({
    dragover(event) {
      if (event.dataTransfer?.types.includes('application/x-dotnote-note')) {
        event.preventDefault()
        if (event.dataTransfer) event.dataTransfer.dropEffect = 'copy'
      }
      return false
    },
    drop(event, view) {
      if (event.dataTransfer?.types.includes('Files')) return true
      const id = event.dataTransfer?.getData('application/x-dotnote-note')
      if (!id) return false
      event.preventDefault()
      const pos =
        view.posAtCoords({ x: event.clientX, y: event.clientY }) ??
        view.state.selection.main.head
      const text = resolveNoteLink?.(id) ?? `[Note](dotnote:${id})`
      view.dispatch({
        changes: { from: pos, insert: text },
        selection: { anchor: pos + text.length },
        userEvent: 'input.drop',
      })
      view.focus()
      return true
    },
  })
}
