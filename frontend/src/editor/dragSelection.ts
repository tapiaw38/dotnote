import type { EditorState } from '@codemirror/state'
import type { EditorView } from '@codemirror/view'

function insideSelection(view: EditorView, event: MouseEvent) {
  const root = view.root as Document
  const selection = root.getSelection?.()
  if (view.state.selection.main.empty || !selection?.rangeCount) return false
  return [...selection.getRangeAt(0).getClientRects()].some(
    (rect) =>
      event.clientX >= rect.left &&
      event.clientX <= rect.right &&
      event.clientY >= rect.top &&
      event.clientY <= rect.bottom,
  )
}

export function enableSelectionDrag(view: EditorView) {
  let dragging: EditorState | null = null
  const press = (event: MouseEvent) => {
    if (event.button !== 0 || event.detail !== 1 || event.shiftKey) return
    if (!view.contentDOM.contains(event.target as Node)) return
    if (event.altKey) {
      const { main } = view.state.selection
      if (!event.ctrlKey && !main.empty)
        view.dispatch({ selection: { anchor: main.head } })
      return
    }
    if (!view.hasFocus && !view.state.selection.main.empty) view.focus()
    if (insideSelection(view, event)) event.stopPropagation()
  }
  const start = (event: DragEvent) => {
    dragging = view.contentDOM.contains(event.target as Node)
      ? view.state
      : null
  }
  const editable = () => {
    view.contentDOM.contentEditable = 'true'
  }
  const drop = (event: DragEvent) => {
    if (!dragging || view.dom.contains(event.target as Node)) return
    view.contentDOM.contentEditable = 'false'
    setTimeout(editable)
  }
  const end = () => {
    if (!dragging) return
    const { doc, selection } = dragging
    dragging = null
    editable()
    if (view.state.doc === doc && !view.state.selection.eq(selection))
      view.dispatch({ selection })
  }
  view.dom.addEventListener('mousedown', press, true)
  view.dom.addEventListener('dragstart', start)
  window.addEventListener('drop', drop, true)
  window.addEventListener('dragend', end)
  return () => {
    view.dom.removeEventListener('mousedown', press, true)
    view.dom.removeEventListener('dragstart', start)
    window.removeEventListener('drop', drop, true)
    window.removeEventListener('dragend', end)
  }
}
