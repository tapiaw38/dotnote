import { isolateHistory } from '@codemirror/commands'
import { EditorView } from '@codemirror/view'
import { ghostState } from './ghostText'

export function suggestionKeys({
  enabled,
  idle,
  invalidate,
  hide,
}: {
  enabled: () => boolean
  idle: () => boolean
  invalidate: () => void
  hide: (view: EditorView) => void
}) {
  return [
    {
      key: 'Tab',
      run(view: EditorView) {
        const ghost = view.state.field(ghostState)
        if (
          !enabled() ||
          !ghost ||
          view.state.selection.main.head !== ghost.pos
        )
          return false
        view.dispatch({
          changes: { from: ghost.pos, insert: ghost.text },
          selection: { anchor: ghost.pos + ghost.text.length },
          userEvent: 'input.complete',
          annotations: isolateHistory.of('full'),
        })
        return true
      },
    },
    {
      key: 'Escape',
      run(view: EditorView) {
        if (!view.state.field(ghostState) && idle()) return false
        invalidate()
        hide(view)
        return true
      },
    },
  ]
}
