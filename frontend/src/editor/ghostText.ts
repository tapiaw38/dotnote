import { isolateHistory } from '@codemirror/commands'
import { StateEffect, StateField } from '@codemirror/state'
import { Decoration, EditorView, WidgetType } from '@codemirror/view'

type Ghost = { pos: number; text: string } | null

export const display = StateEffect.define<Ghost>()

const tappable = import.meta.env.MODE === 'mobile'

export function acceptGhost(view: EditorView) {
  const ghost = view.state.field(ghostState)
  if (!ghost || view.state.selection.main.head !== ghost.pos) return false
  view.dispatch({
    changes: { from: ghost.pos, insert: ghost.text },
    selection: { anchor: ghost.pos + ghost.text.length },
    userEvent: 'input.complete',
    annotations: isolateHistory.of('full'),
  })
  return true
}

class GhostText extends WidgetType {
  constructor(readonly text: string) {
    super()
  }
  eq(other: GhostText) {
    return this.text === other.text
  }
  toDOM(view: EditorView) {
    const document = view.dom.ownerDocument
    const ghost = document.createElement('span')
    ghost.className = 'ai-ghost'
    if (tappable) {
      ghost.classList.add('tappable')
      ghost.setAttribute('role', 'button')
      ghost.setAttribute('aria-label', `Accept suggestion: ${this.text}`)
      ghost.addEventListener('mousedown', (event) => event.preventDefault())
      ghost.addEventListener('click', () => acceptGhost(view))
    } else ghost.setAttribute('aria-hidden', 'true')
    ghost.textContent = this.text
    const hint = document.createElement('kbd')
    hint.className = 'ai-ghost-hint'
    hint.textContent = 'Tab'
    ghost.append(hint)
    return ghost
  }
}

export const ghostState = StateField.define<Ghost>({
  create: () => null,
  update(ghost, transaction) {
    if (transaction.docChanged || transaction.selection !== undefined)
      ghost = null
    for (const effect of transaction.effects)
      if (effect.is(display)) ghost = effect.value
    return ghost
  },
  provide: (field) =>
    EditorView.decorations.from(field, (ghost) =>
      ghost
        ? Decoration.set([
            Decoration.widget({
              widget: new GhostText(ghost.text),
              side: 1,
            }).range(ghost.pos),
          ])
        : Decoration.none,
    ),
})
