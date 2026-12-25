import { EditorSelection } from '@codemirror/state'
import type { EditorView } from '@codemirror/view'

export type LineFormat = 'heading' | 'bullet' | 'number' | 'task' | 'quote'

const prefixes = {
  bullet: /^[-+*][ \t]+(?!\[[ xX]\][ \t])/,
  number: /^\d{1,9}[.)][ \t]+/,
  task: /^[-+*][ \t]+\[[ xX]\](?:[ \t]+|$)/,
  quote: /^>[ \t]?/,
}

function selectedLines(view: EditorView) {
  const {
    doc,
    selection: {
      main: { from, to },
    },
  } = view.state
  const first = doc.lineAt(from)
  const last = doc.lineAt(to > from ? to - 1 : to)
  return Array.from({ length: last.number - first.number + 1 }, (_, i) =>
    doc.line(first.number + i),
  )
}

export function formatLines(view: EditorView, kind: LineFormat) {
  const lines = selectedLines(view).flatMap((line) => {
    const indent = line.text.match(/^[ \t]*/)?.[0] ?? ''
    const text = line.text.slice(indent.length)
    return text ? [{ from: line.from + indent.length, text }] : []
  })
  const heading = /^(#{1,6})(?:[ \t]+|$)/
  const list = /^(?:[-+*]|\d{1,9}[.)])[ \t]+(?:\[[ xX]\](?:[ \t]+|$))?/
  const remove =
    kind !== 'heading' && lines.every(({ text }) => prefixes[kind].test(text))
  const changes = view.state.changes(
    lines.flatMap(({ from, text }, index) => {
      if (kind === 'heading') {
        const match = text.match(heading)
        const hashes = match?.[1] ?? ''
        return {
          from,
          to: from + (match?.[0].length ?? 0),
          insert: hashes.length === 6 ? '' : `${hashes}# `,
        }
      }
      const own = text.match(prefixes[kind])?.[0]
      if (remove) return { from, to: from + (own?.length ?? 0), insert: '' }
      if (own) return []
      const previous = kind === 'quote' ? '' : (text.match(list)?.[0] ?? '')
      const marker = {
        bullet: '- ',
        number: `${index + 1}. `,
        task: '- [ ] ',
        quote: '> ',
      }[kind]
      return { from, to: from + previous.length, insert: marker }
    }),
  )
  if (changes.empty) return
  const { from, to, anchor, head } = view.state.selection.main
  const start = changes.mapPos(from, 1)
  const end = Math.max(start, changes.mapPos(to, -1))
  view.dispatch({
    changes,
    selection:
      anchor <= head
        ? EditorSelection.range(start, end)
        : EditorSelection.range(end, start),
    userEvent: 'input.format',
  })
}

export function insertLink(view: EditorView) {
  const { from, to } = view.state.selection.main
  const label = view.state
    .sliceDoc(from, to)
    .replace(/([\\[\]])/g, '\\$1')
    .replace(/\n/g, ' ')
  view.dispatch({
    changes: { from, to, insert: `[${label}]()` },
    selection: { anchor: from + label.length + 3 },
    userEvent: 'input.format',
  })
}

export function insertCodeBlock(view: EditorView) {
  const lines = selectedLines(view)
  const from = lines[0]!.from
  const to = lines.at(-1)!.to
  const body = view.state.sliceDoc(from, to)
  let length = 3
  for (const run of body.matchAll(/`+/g))
    length = Math.max(length, run[0].length + 1)
  const fence = '`'.repeat(length)
  const { anchor, head } = view.state.selection.main
  const offset = fence.length + 1
  view.dispatch({
    changes: { from, to, insert: `${fence}\n${body}\n${fence}` },
    selection: {
      anchor: Math.min(anchor, to) + offset,
      head: Math.min(head, to) + offset,
    },
    userEvent: 'input.format',
  })
}
