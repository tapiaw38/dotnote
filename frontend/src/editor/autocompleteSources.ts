import {
  type Completion,
  type CompletionContext,
  type CompletionSource,
} from '@codemirror/autocomplete'
import { EditorView } from '@codemirror/view'
import { fenceLanguages } from './fenceCompletion'
import { type AutocompleteHooks } from './autocomplete'
import { lineBeforeCursor } from './cursorLine'
import { slashItems, applySlashItem, alertTypes } from './slashItems'
import { noteLinkSource } from './noteLinkSource'
import { emojiSource } from './emojiSource'

const slashSource =
  (hooks: AutocompleteHooks): CompletionSource =>
  (context: CompletionContext) => {
    if (!context.explicit && context.matchBefore(/x^/)) return null
    const { line, before, head } = lineBeforeCursor(context.state)
    const match = /^\/([A-Za-z0-9-]*)$/.exec(before)
    if (!match) return null
    const query = match[1].toLowerCase()
    const options = slashItems
      .filter((item) => item.label.toLowerCase().includes(query))
      .map((item) => ({
        label: item.label,
        detail: item.detail,
        type: 'keyword',
        apply: (
          view: EditorView,
          completion: Completion,
          from: number,
          to: number,
        ) => applySlashItem(item, hooks, view, completion, from, to),
      }))
    if (!options.length) return null
    return {
      from: line.from,
      to: head,
      options,
      filter: false,
    }
  }

const alertSource: CompletionSource = (context: CompletionContext) => {
  const { line, before, head } = lineBeforeCursor(context.state)
  const match = /^(>\s*\[!)([A-Za-z]*)$/.exec(before)
  if (!match) return null
  const query = match[2].toLowerCase()
  const options = alertTypes
    .filter((type) => type.toLowerCase().startsWith(query))
    .map((type) => ({
      label: type,
      detail: 'GitHub alert',
      type: 'keyword',
      apply: `${type}]`,
    }))
  if (!options.length) return null
  return {
    from: line.from + match[1].length,
    to: head,
    options,
    filter: false,
  }
}

export function createAutocompleteSources(
  hooks: AutocompleteHooks,
): CompletionSource[] {
  return [
    slashSource(hooks),
    noteLinkSource(hooks),
    alertSource,
    emojiSource,
    fenceLanguages,
  ]
}
