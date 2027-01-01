import { indentLess, indentMore } from '@codemirror/commands'
import { EditorSelection } from '@codemirror/state'
import type { EditorView } from '@codemirror/view'
import type { BlockKind } from './editor.types'
import { moveListItems } from './listKeys'

const listMarker = /^(\s*)(?:[-*+] \[[ xX]\] |[-*+] |\d+[.)] )?/

const prefixes: Partial<Record<BlockKind, (index: number) => string>> = {
  bullet: () => '- ',
  ordered: (index) => `${index + 1}. `,
  task: () => '- [ ] ',
}

const same: Partial<Record<BlockKind, RegExp>> = {
  bullet: /^\s*[-*+] (?!\[[ xX]\] )/,
  ordered: /^\s*\d+[.)] /,
  task: /^\s*[-*+] \[[ xX]\] /,
}

function selectedLines(view: EditorView) {
  const { doc, selection } = view.state
  const first = doc.lineAt(selection.main.from).number
  const last = doc.lineAt(selection.main.to).number
  return Array.from({ length: last - first + 1 }, (_, at) =>
    doc.line(first + at),
  )
}

function rewrite(
  view: EditorView,
  change: (text: string, index: number) => { cut: number; insert: string },
) {
  const changes = view.state.changes(
    selectedLines(view).map((line, index) => {
      const { cut, insert } = change(line.text, index)
      return { from: line.from, to: line.from + cut, insert }
    }),
  )
  view.dispatch({
    changes,
    selection: view.state.selection.map(changes, 1),
    scrollIntoView: true,
    userEvent: 'input.format',
  })
}

function toggleList(view: EditorView, kind: BlockKind) {
  const lines = selectedLines(view)
  const active = lines.every((line) => same[kind]!.test(line.text))
  rewrite(view, (text, index) => {
    const [marker, space] = listMarker.exec(text)!
    return {
      cut: marker.length,
      insert: space + (active ? '' : prefixes[kind]!(index)),
    }
  })
}

function cycleHeading(view: EditorView) {
  rewrite(view, (text) => {
    const marker = /^(#{1,6}) /.exec(text)
    if (!marker) return { cut: 0, insert: '# ' }
    const level = marker[1].length
    return {
      cut: marker[0].length,
      insert: level < 3 ? `${'#'.repeat(level + 1)} ` : '',
    }
  })
}

function toggleQuote(view: EditorView) {
  const active = selectedLines(view).every((line) => /^> ?/.test(line.text))
  rewrite(view, (text) =>
    active
      ? { cut: /^> ?/.exec(text)![0].length, insert: '' }
      : { cut: 0, insert: '> ' },
  )
}

function insertLink(view: EditorView) {
  const { from, to } = view.state.selection.main
  const text = view.state.sliceDoc(from, to)
  const url = /^https?:\/\/\S+$/.test(text)
  const insert = url ? `[](${text})` : `[${text}]()`
  const at = url || !text ? from + 1 : from + insert.length - 1
  view.dispatch({
    changes: { from, to, insert },
    selection: EditorSelection.cursor(at),
    scrollIntoView: true,
    userEvent: 'input.format',
  })
}

function insertFence(view: EditorView) {
  const lines = selectedLines(view)
  const from = lines[0].from
  const to = lines[lines.length - 1].to
  const body = view.state.sliceDoc(from, to)
  view.dispatch({
    changes: { from, to, insert: `\`\`\`\n${body}\n\`\`\`` },
    selection: EditorSelection.range(from + 4, from + 4 + body.length),
    scrollIntoView: true,
    userEvent: 'input.format',
  })
}

export function applyBlock(view: EditorView, kind: BlockKind) {
  switch (kind) {
    case 'heading':
      return cycleHeading(view)
    case 'quote':
      return toggleQuote(view)
    case 'bullet':
    case 'ordered':
    case 'task':
      return toggleList(view, kind)
    case 'indent':
      return void (moveListItems(view, 1) || indentMore(view))
    case 'outdent':
      return void (moveListItems(view, -1) || indentLess(view))
    case 'link':
      return insertLink(view)
    case 'fence':
      return insertFence(view)
  }
}
