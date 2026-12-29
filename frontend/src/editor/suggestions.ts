import { Prec } from '@codemirror/state'
import type { EditorState, Extension } from '@codemirror/state'
import { EditorView, keymap } from '@codemirror/view'
import type { ViewUpdate } from '@codemirror/view'
import type { SuggestionTransport } from './editor.types'
import { nearbyNoteLinks, suggestionContext } from './suggestionContext'
import { ghostState, display } from './ghostText'
import { changesWritingContext } from './typingChanges'
import { suggestionKeys } from './suggestionKeys'

const idleTransport: SuggestionTransport = {
  suggest: async () => null,
  cancel: () => undefined,
}

function writingContext(state: EditorState, title: string | undefined) {
  const { main, ranges } = state.selection
  if (!main.empty || ranges.length !== 1) return null
  const pos = main.head
  const context = suggestionContext(state.doc, pos, title)
  if (
    context.before.trim().length < 2 ||
    new TextEncoder().encode(context.before + context.after).length > 4 * 1024
  )
    return null
  return { pos, context }
}

function discard(
  cancel: SuggestionTransport['cancel'],
  id: string,
  failed: () => void,
) {
  try {
    const result = cancel(id)
    if (result && typeof (result as Promise<void>).catch === 'function')
      void (result as Promise<void>).catch(() => {})
  } catch {
    failed()
  }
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
      discard(cancel, id, () => (pending = null))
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
    const at = writingContext(state, title?.())
    if (!at) return
    const { pos, context } = at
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
  const bindings = suggestionKeys({
    enabled: () => enabled,
    idle: () => timer === undefined && pending === null,
    invalidate,
    hide,
  })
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
