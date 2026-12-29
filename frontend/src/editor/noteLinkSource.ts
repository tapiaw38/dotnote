import {
  type Completion,
  type CompletionContext,
  type CompletionSource,
} from '@codemirror/autocomplete'
import { EditorView } from '@codemirror/view'
import { type AutocompleteHooks } from './autocomplete'
import { lineBeforeCursor } from './cursorLine'

export const noteLinkSource =
  (hooks: AutocompleteHooks): CompletionSource =>
  (context: CompletionContext) => {
    const { before, head } = lineBeforeCursor(context.state)
    const match = /(?:^|[^!\[])\[\[([^\]\n]*)$/.exec(before)
    if (!match) return null
    const query = match[1]
    const from = head - query.length - 2
    const trimmed = query.trim()
    const notes = trimmed
      ? hooks.noteSuggestions(trimmed)
      : hooks.noteSuggestions('')
    const options: Completion[] = notes.slice(0, 20).map((note) => ({
      label: note.title || 'Untitled note',
      detail: note.notebook,
      info: note.body.slice(0, 300),
      type: 'text',
      apply: (
        view: EditorView,
        _completion: unknown,
        start: number,
        end: number,
      ) => {
        const link = hooks.noteLinkText({ id: note.id, title: note.title })
        view.dispatch({
          changes: { from: start, to: end, insert: link },
          selection: { anchor: start + link.length },
          userEvent: 'input.complete',
        })
      },
    }))
    if (trimmed && notes.length === 0) {
      options.push({
        label: `Create note «${trimmed}»`,
        detail: 'New note',
        type: 'text',
        apply: (
          view: EditorView,
          _completion: unknown,
          start: number,
          end: number,
        ) => {
          void hooks.createNoteFromQuery(trimmed).then((note) => {
            if (!note) return
            const link = hooks.noteLinkText(note)
            view.dispatch({
              changes: { from: start, to: end, insert: link },
              selection: { anchor: start + link.length },
              userEvent: 'input.complete',
            })
            void hooks.openNote(note.id)
          })
        },
      })
    }
    if (!options.length) return null
    return { from, to: head, options, filter: false }
  }
