import { Prec, StateField } from '@codemirror/state'
import { EditorView, keymap, showTooltip, type Tooltip } from '@codemirror/view'
import type { PasteLinks } from './editor.types'
import {
  type Offer,
  closeOffer,
  pastedURL,
  mapped,
  unchanged,
  requests,
} from './pasteOffer'
import { options } from './pasteOptions'

export function urlPaste(links: PasteLinks) {
  const creators = new WeakMap<object, Tooltip['create']>()
  const offer = StateField.define<Offer | null>({
    create: () => null,
    update(value, transaction) {
      if (transaction.effects.some((effect) => effect.is(closeOffer)))
        return null
      const pasted = pastedURL(transaction)
      if (pasted) return { ...pasted, id: {} }
      if (!value) return null
      if (transaction.selection || transaction.isUserEvent('input')) return null
      if (transaction.isUserEvent('delete')) return null
      if (!transaction.docChanged) return value
      const next = { ...mapped(value, transaction), id: value.id }
      return unchanged(transaction.state, next) ? next : null
    },
    provide: (field) =>
      showTooltip.computeN([field], (state): Tooltip[] => {
        const pasted = state.field(field)
        if (!pasted) return []
        const create =
          creators.get(pasted.id) ??
          ((view: EditorView) =>
            options(view, () => view.state.field(field), pasted.url, links))
        creators.set(pasted.id, create)
        return [{ pos: pasted.to, create }]
      }),
  })
  const offerKey = (key: string, run: (view: EditorView) => boolean) => ({
    key,
    run: (view: EditorView) => Boolean(view.state.field(offer)) && run(view),
  })
  return [
    requests,
    offer,
    Prec.highest(
      keymap.of([
        offerKey('Alt-Enter', (view) => {
          const first = view.dom.querySelector<HTMLElement>(
            '.dn-paste-options button',
          )
          first?.focus()
          return Boolean(first)
        }),
        offerKey('Escape', (view) => {
          view.dispatch({ effects: closeOffer.of(null) })
          return false
        }),
      ]),
    ),
  ]
}
