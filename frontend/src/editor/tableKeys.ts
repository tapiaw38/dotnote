import { ensureSyntaxTree } from '@codemirror/language'
import { Prec, type EditorState } from '@codemirror/state'
import { keymap, type EditorView } from '@codemirror/view'

type Cell = { from: number; to: number }

export function rowCells(text: string, start = 0): Cell[] {
  const pipes: number[] = []
  for (let i = 0; i < text.length; i++) {
    if (text[i] === '\\') i++
    else if (text[i] === '|') pipes.push(i)
  }
  const end = text.trimEnd().length
  if (pipes.at(-1) !== end - 1) pipes.push(end)
  return pipes.slice(1).map((pipe, index) => {
    const open = pipes[index] + 1
    const raw = text.slice(open, pipe)
    const content = raw.trim()
    const from = content
      ? open + raw.indexOf(content)
      : open + Math.min(1, raw.length)
    return { from: start + from, to: start + from + content.length }
  })
}

function tableLines(state: EditorState) {
  const { main } = state.selection
  const line = state.doc.lineAt(main.head)
  if (main.anchor < line.from || main.anchor > line.to) return null
  if (!/^\s*\|/.test(line.text)) return null
  const at = line.from + line.text.indexOf('|')
  let node = ensureSyntaxTree(state, line.to, 50)?.resolveInner(at, 1)
  while (node && node.name !== 'Table') node = node.parent ?? undefined
  if (!node) return null
  const first = state.doc.lineAt(node.from).number
  let last = first + 1
  while (
    last < state.doc.lines &&
    state.doc.line(last + 1).from <= node.to &&
    /^\s*\|/.test(state.doc.line(last + 1).text)
  )
    last++
  return { first, last, row: line.number }
}

const cellsOf = (state: EditorState, row: number) => {
  const line = state.doc.line(row)
  return rowCells(line.text, line.from)
}

function columnAt(cells: Cell[], head: number) {
  let column = 0
  while (column + 1 < cells.length && cells[column + 1].from <= head) column++
  return column
}

function select(view: EditorView, cell: Cell) {
  const text = view.state.sliceDoc(cell.from, cell.to)
  const placeholder = /^Column \d+$/.test(text)
  view.dispatch({
    selection: { anchor: placeholder ? cell.from : cell.to, head: cell.to },
    scrollIntoView: true,
    userEvent: 'select',
  })
}

function addRow(view: EditorView, row: number, column: number) {
  const { doc } = view.state
  const line = doc.line(row)
  const indent = /^\s*/.exec(line.text)?.[0] ?? ''
  const columns = rowCells(line.text).length
  const text = `${indent}|${'  |'.repeat(columns)}`
  const cell = rowCells(text)[Math.min(column, columns - 1)]
  view.dispatch({
    changes: { from: line.to, insert: `\n${text}` },
    selection: { anchor: line.to + 1 + cell.from },
    scrollIntoView: true,
    userEvent: 'input',
  })
}

function move(view: EditorView, step: 1 | -1) {
  const table = tableLines(view.state)
  if (!table) return false
  const { first, last, row } = table
  const separator = first + 1
  const cells = cellsOf(view.state, row)
  const target = columnAt(cells, view.state.selection.main.head) + step
  if (row !== separator && target >= 0 && target < cells.length) {
    select(view, cells[target])
    return true
  }
  let next = row + step
  if (next === separator) next += step
  if (next < first) return true
  if (next > last) {
    addRow(view, last, 0)
    return true
  }
  const others = cellsOf(view.state, next)
  const cell = step === 1 ? others[0] : others.at(-1)
  if (cell) select(view, cell)
  return true
}

function nextRow(view: EditorView) {
  const table = tableLines(view.state)
  if (!table) return false
  const { first, last, row } = table
  const { doc, selection } = view.state
  const line = doc.line(row)
  if (
    selection.main.empty &&
    selection.main.head <= line.from + line.text.indexOf('|')
  )
    return false
  const cells = cellsOf(view.state, row)
  const column = row === first + 1 ? 0 : columnAt(cells, selection.main.head)
  let next = row + 1
  if (next === first + 1) next++
  if (next <= last) {
    const others = cellsOf(view.state, next)
    const cell = others[Math.min(column, others.length - 1)]
    if (cell) select(view, cell)
    return true
  }
  const blank = row > first + 1 && cells.every((cell) => cell.from === cell.to)
  if (!blank) {
    addRow(view, last, column)
    return true
  }
  const from = row > first + 2 ? line.from : line.to
  const after = row < doc.lines && !doc.line(row + 1).text.trim()
  const insert = row > first + 2 ? '' : '\n'
  view.dispatch({
    changes: { from, to: line.to, insert },
    selection: { anchor: from + insert.length },
    scrollIntoView: true,
    userEvent: 'input',
  })
  if (after && insert) {
    const blankLine = view.state.doc.lineAt(from + insert.length)
    view.dispatch({
      changes: { from: blankLine.from, to: blankLine.to + 1 },
      userEvent: 'input',
    })
  }
  return true
}

export function tableKeys(typing: (view: EditorView) => boolean) {
  const inTable = (run: (view: EditorView) => boolean) => (view: EditorView) =>
    !view.state.readOnly && typing(view) && run(view)
  return Prec.high(
    keymap.of([
      {
        key: 'Tab',
        run: inTable((view) => move(view, 1)),
        shift: inTable((view) => move(view, -1)),
      },
      { key: 'Enter', run: inTable(nextRow) },
    ]),
  )
}
