import { StateEffect, StateField } from '@codemirror/state'
import { Decoration, EditorView, WidgetType } from '@codemirror/view'

type Ghost = { pos: number; text: string } | null

export const display = StateEffect.define<Ghost>()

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
    ghost.setAttribute('aria-hidden', 'true')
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
