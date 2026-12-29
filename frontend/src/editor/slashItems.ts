import { isolateHistory } from '@codemirror/commands'
import { pickedCompletion, type Completion } from '@codemirror/autocomplete'
import { StateEffect, StateField } from '@codemirror/state'
import { EditorView } from '@codemirror/view'
import { type AutocompleteHooks } from './autocomplete'

export const alertTypes = ['NOTE', 'TIP', 'IMPORTANT', 'WARNING', 'CAUTION']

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

export const slashItems: SlashItem[] = [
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

export const pendingAttachments = StateField.define<
  ReadonlyMap<symbol, number>
>({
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

export function applySlashItem(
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
