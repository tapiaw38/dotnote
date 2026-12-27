import { Prec, StateEffect, StateField } from '@codemirror/state'
import type { Extension, Transaction } from '@codemirror/state'
import { isolateHistory } from '@codemirror/commands'
import { Decoration, EditorView, WidgetType, keymap } from '@codemirror/view'
import type { ViewUpdate } from '@codemirror/view'
import type { SuggestionTransport } from './editor.types'
import { nearbyNoteLinks, suggestionContext } from './suggestionContext'

type Ghost = { pos: number; text: string } | null
const display = StateEffect.define<Ghost>()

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

const ghostState = StateField.define<Ghost>({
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

const nonTypingInputs = [
  'input.paste',
  'input.drop',
  'input.complete',
  'input.indent',
]

function changesWritingContext(transaction: Transaction) {
  if (transaction.isUserEvent('input.type')) return true
  if (transaction.isUserEvent('delete.backward')) return true
  return (
    transaction.isUserEvent('input') &&
    !nonTypingInputs.some((event) => transaction.isUserEvent(event))
  )
}

const idleTransport: SuggestionTransport = {
  suggest: async () => null,
  cancel: () => undefined,
}

export function createInlineSuggestions({
  suggest,
  cancel,
  title,
  linkedNoteId,
  delay = 450,
}: SuggestionTransport = idleTransport) {
  let enabled = false
  let generation = 0
  let timer: ReturnType<typeof setTimeout> | undefined
  let pending: { version: number; id: string } | null = null

  function invalidate() {
    generation++
    clearTimeout(timer)
    timer = undefined
    if (pending) {
      const { id } = pending
      pending = null
      try {
        const result = cancel(id)
        if (result && typeof (result as Promise<void>).catch === 'function')
          void (result as Promise<void>).catch(() => {})
      } catch {
        pending = null
      }
    }
  }
  function hide(view: EditorView) {
    if (view.state.field(ghostState, false))
      view.dispatch({ effects: display.of(null) })
  }
  function update(change: ViewUpdate) {
    const { view, state } = change
    if (!change.docChanged && !change.selectionSet && !change.focusChanged)
      return
    invalidate()
    if (!view.hasFocus) {
      const version = generation
      queueMicrotask(() => {
        if (version === generation && !view.hasFocus && view.dom.isConnected)
          hide(view)
      })
      return
    }
    if (
      !enabled ||
      view.composing ||
      !change.transactions.some(changesWritingContext)
    )
      return
    const { main, ranges } = state.selection
    if (!main.empty || ranges.length !== 1) return
    const pos = main.head
    const context = suggestionContext(state.doc, pos, title?.())
    if (
      context.before.trim().length < 2 ||
      new TextEncoder().encode(context.before + context.after).length > 4 * 1024
    )
      return
    const doc = state.doc
    const version = generation
    const stillAtCursor = () =>
      enabled &&
      version === generation &&
      view.hasFocus &&
      !view.composing &&
      view.state.doc === doc &&
      view.state.selection.ranges.length === 1 &&
      view.state.selection.main.empty &&
      view.state.selection.main.head === pos
    timer = setTimeout(async () => {
      timer = undefined
      if (!stillAtCursor()) return
      const id = crypto.randomUUID()
      pending = { version, id }
      try {
        const noteId = linkedNoteId?.()
        const linked = noteId
          ? { noteId, links: nearbyNoteLinks(doc, pos) }
          : {}
        const text = await suggest({ ...context, ...linked, id })
        if (text && stillAtCursor())
          view.dispatch({ effects: display.of({ pos, text }) })
      } catch {
        void 0
      } finally {
        if (pending?.version === version) pending = null
      }
    }, delay)
  }
  const bindings = [
    {
      key: 'Tab',
      run(view: EditorView) {
        const ghost = view.state.field(ghostState)
        if (!enabled || !ghost || view.state.selection.main.head !== ghost.pos)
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
        if (
          !view.state.field(ghostState) &&
          timer === undefined &&
          pending === null
        )
          return false
        invalidate()
        hide(view)
        return true
      },
    },
  ]
  return {
    extension: [
      ghostState,
      EditorView.updateListener.of(update),
      Prec.highest(keymap.of(bindings)),
    ] as Extension,
    invalidate,
    setEnabled(view: EditorView, value: boolean) {
      if (enabled === value) return
      enabled = value
      invalidate()
      hide(view)
    },
  }
}
