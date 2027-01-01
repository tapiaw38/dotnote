import { selectAll } from '@codemirror/commands'
import {
  openSearchPanel,
  selectNextOccurrence,
  selectSelectionMatches,
} from '@codemirror/search'
import type { EditorView } from '@codemirror/view'
import type { EditorCommand } from './editor.types'

export function createCommandRunner(view: EditorView) {
  return (name: EditorCommand) => {
    view.focus()
    if (name === 'selectNextOccurrence') {
      selectNextOccurrence(view)
    } else if (name === 'selectAllOccurrences') {
      selectSelectionMatches(view)
    } else if (name === 'find') {
      openSearchPanel(view)
    } else if (name === 'selectAll') {
      selectAll(view)
    } else if (name === 'delete') {
      view.dispatch(view.state.replaceSelection(''), {
        userEvent: 'delete.selection',
      })
    } else if (name === 'paste') {
      void navigator.clipboard
        .readText()
        .then((text) =>
          view.dispatch(view.state.replaceSelection(text), {
            userEvent: 'input.paste',
          }),
        )
        .catch(() => undefined)
    } else {
      document.execCommand(name)
    }
  }
}
