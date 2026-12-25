import { EditorSelection } from '@codemirror/state'
import { EditorView } from '@codemirror/view'

export const doubleClickLine = EditorView.mouseSelectionStyle.of(
  (view, event) => {
    if (event.button !== 0 || event.detail !== 2) return null
    const at = (e: MouseEvent) =>
      view.posAtCoords({ x: e.clientX, y: e.clientY }, false)
    let start = at(event)
    return {
      get(current) {
        const first = view.state.doc.lineAt(start)
        const last = view.state.doc.lineAt(at(current))
        return last.from < first.from
          ? EditorSelection.single(first.to, last.from)
          : EditorSelection.single(first.from, last.to)
      },
      update(update) {
        if (update.docChanged) start = update.changes.mapPos(start)
        return update.docChanged
      },
    }
  },
)
