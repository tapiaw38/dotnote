import { isolateHistory } from '@codemirror/commands'
import {
  autocompletion,
  closeCompletion,
  completionKeymap,
  completionStatus,
  pickedCompletion,
  startCompletion,
  type Completion,
  type CompletionContext,
  type CompletionSource,
} from '@codemirror/autocomplete'
import {
  Prec,
  StateEffect,
  StateField,
  type EditorState,
} from '@codemirror/state'
import { EditorView, keymap } from '@codemirror/view'
import { fenceLanguages } from './fenceCompletion'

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

const alertTypes = ['NOTE', 'TIP', 'IMPORTANT', 'WARNING', 'CAUTION']

type SlashItem = {
  label: string
  detail: string
  insert: string
  select?: [number, number?]
  run?: 'table' | 'image'
}

const block = (label: string, insert: string): SlashItem => ({
  label,
  detail: insert.trim(),
  insert,
})

const slashItems: SlashItem[] = [
  block('Heading 1', '# '),
  block('Heading 2', '## '),
  block('Heading 3', '### '),
  block('Heading 4', '#### '),
  block('Bulleted list', '- '),
  block('Numbered list', '1. '),
  block('Task list', '- [ ] '),
  { label: 'Code block', detail: '```', insert: '```\n\n```', select: [3] },
  block('Blockquote', '> '),
  block('Horizontal rule', '---\n'),
  {
    label: 'Table',
    detail: '| |',
    insert: '| Column 1 | Column 2 |\n| --- | --- |\n|  |  |\n',
    select: [2, 10],
    run: 'table',
  },
  { label: 'Image', detail: '![]()', insert: '', run: 'image' },
  {
    label: 'Remote image',
    detail: '![](https://)',
    insert: '![alt](https://)',
    select: [15],
  },
  ...alertTypes.map((type) => ({
    label: `${type[0]}${type.slice(1).toLowerCase()} alert`,
    detail: `> [!${type}]`,
    insert: `> [!${type}]\n> `,
  })),
  { label: 'Link', detail: '[]()', insert: '[text](url)', select: [1, 5] },
  { label: 'Note link', detail: '[[', insert: '[[' },
]

const awaitAttachment = StateEffect.define<{ key: symbol; pos: number }>()
const pendingAttachments = StateField.define<ReadonlyMap<symbol, number>>({
  create: () => new Map(),
  update(value, tr) {
    let next = value
    if (tr.docChanged && value.size)
      next = new Map(
        [...value].map(([key, pos]) => [key, tr.changes.mapPos(pos)]),
      )
    for (const effect of tr.effects)
      if (effect.is(awaitAttachment))
        next = new Map(next).set(effect.value.key, effect.value.pos)
    return next
  },
})

function applySlashItem(
  item: SlashItem,
  hooks: AutocompleteHooks,
  view: EditorView,
  completion: Completion,
  from: number,
  to: number,
) {
  const { doc } = view.state
  const line = doc.lineAt(from)
  const rest = doc.sliceString(to, line.to)
  let insert = item.insert
  let offset = 0
  if (item.run === 'table') {
    const above = line.number > 1 ? doc.line(line.number - 1).text.trim() : ''
    const below =
      line.number < doc.lines ? doc.line(line.number + 1).text.trim() : ''
    if (above) {
      insert = `\n${insert}`
      offset = 1
    }
    if (rest.trim()) insert += '\n'
    else if (!below && line.number < doc.lines) insert = insert.slice(0, -1)
  } else if (item.insert.startsWith('```') && rest) {
    insert += '\n'
  }
  const key = Symbol()
  const [anchor, head = anchor] = item.select ?? [insert.length]
  view.dispatch({
    changes: { from, to, insert },
    selection: { anchor: from + offset + anchor, head: from + offset + head },
    effects: item.run === 'image' ? awaitAttachment.of({ key, pos: from }) : [],
    annotations: [pickedCompletion.of(completion), isolateHistory.of('full')],
    scrollIntoView: true,
    userEvent: 'input.complete',
  })
  if (item.run !== 'image') return
  void hooks.pickAttachment?.().then((link) => {
    const pos = view.state.field(pendingAttachments, false)?.get(key)
    if (!link || pos === undefined) return
    view.dispatch({
      changes: { from: pos, insert: link },
      selection: { anchor: pos + link.length },
      annotations: isolateHistory.of('full'),
      scrollIntoView: true,
      userEvent: 'input.complete',
    })
    view.focus()
  })
}

let emojiData: Record<string, string> | undefined
let emojiLoader: Promise<Record<string, string>> | undefined

async function loadEmoji() {
  if (emojiData) return emojiData
  emojiLoader ??= import('./data/emoji.json').then((module) => {
    emojiData = (module.default ?? module) as Record<string, string>
    return emojiData
  })
  return emojiLoader
}

function lineBeforeCursor(state: EditorState) {
  const head = state.selection.main.head
  const line = state.doc.lineAt(head)
  return { line, before: state.sliceDoc(line.from, head), head }
}

export function createAutocompleteSources(
  hooks: AutocompleteHooks,
): CompletionSource[] {
  const slash: CompletionSource = (context: CompletionContext) => {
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

  const noteLink: CompletionSource = (context: CompletionContext) => {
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

  const alerts: CompletionSource = (context: CompletionContext) => {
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

  const emoji: CompletionSource = async (context: CompletionContext) => {
    const { before, head } = lineBeforeCursor(context.state)
    const match = /(?:^|[^\w:]):([a-zA-Z0-9_+-]{2,})$/.exec(before)
    if (!match) return null
    const query = match[1].toLowerCase()
    const data = await loadEmoji()
    const popular = [
      'rocket',
      'fire',
      'tada',
      'heart',
      'smile',
      '+1',
      'warning',
    ]
    const rank = (name: string) => {
      const at = popular.indexOf(name)
      return at < 0 ? 100 : at
    }
    const options = Object.entries(data)
      .filter(([name]) => name.toLowerCase().includes(query))
      .sort(([a], [b]) => {
        const ap = a.startsWith(query) ? 0 : 1
        const bp = b.startsWith(query) ? 0 : 1
        return ap - bp || rank(a) - rank(b) || a.localeCompare(b)
      })
      .slice(0, 40)
      .map(([name, emojiChar]) => ({
        label: `:${name}:`,
        detail: emojiChar,
        type: 'text',
        apply: emojiChar,
      }))
    if (!options.length) return null
    const from = head - query.length - 1
    return { from, to: head, options, filter: false }
  }

  return [slash, noteLink, alerts, emoji, fenceLanguages]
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
