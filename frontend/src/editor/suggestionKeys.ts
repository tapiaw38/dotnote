import { EditorView } from '@codemirror/view'
import { acceptGhost, ghostState } from './ghostText'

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
      run: (view: EditorView) => enabled() && acceptGhost(view),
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
