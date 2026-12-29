import {
  autocompletion,
  closeCompletion,
  completionKeymap,
  completionStatus,
  startCompletion,
  type CompletionSource,
} from '@codemirror/autocomplete'
import { Prec, StateEffect, StateField } from '@codemirror/state'
import { EditorView, keymap } from '@codemirror/view'
import { pendingAttachments } from './slashItems'

export type AutocompleteHooks = {
  noteSuggestions: (query: string) => {
    id: string
    title: string
    body: string
    notebook: string
  }[]
  createNoteFromQuery: (
    query: string,
  ) => Promise<{ id: string; title: string } | null>
  openNote: (id: string) => void | Promise<void>
  noteLinkText: (note: { id: string; title: string }) => string
  pickAttachment?: () => Promise<string>
}

const dismissCompletion = StateEffect.define<null>()

const dismissedCompletion = StateField.define<boolean>({
  create: () => false,
  update(dismissed, tr) {
    if (tr.effects.some((effect) => effect.is(dismissCompletion))) return true
    if (tr.isUserEvent('delete')) return dismissed
    return tr.docChanged || tr.selection ? false : dismissed
  },
})

const reopenOnErase = EditorView.updateListener.of(
  ({ view, state, transactions }) => {
    if (!transactions.some((tr) => tr.isUserEvent('delete.backward'))) return
    if (completionStatus(state) || state.field(dismissedCompletion)) return
    if (state.selection.main.empty) startCompletion(view)
  },
)

const menuKeymap = Prec.highest(
  keymap.of(
    completionKeymap.map((binding) =>
      binding.key === 'Escape'
        ? {
            ...binding,
            run: (view: EditorView) => {
              const shown = completionStatus(view.state) === 'active'
              closeCompletion(view)
              if (shown) view.dispatch({ effects: dismissCompletion.of(null) })
              return shown
            },
          }
        : binding,
    ),
  ),
)

export function autocompleteExtension(sources: CompletionSource[]) {
  return [
    pendingAttachments,
    dismissedCompletion,
    reopenOnErase,
    menuKeymap,
    autocompletion({
      defaultKeymap: false,
      override: sources,
      activateOnTyping: true,
      closeOnBlur: true,
      icons: false,
    }),
  ]
}
