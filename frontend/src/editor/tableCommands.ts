import type { EditorView } from '@codemirror/view'
import { parseTableLines, type ParsedTable, serializeTable } from './tableParse'
import { alignColumn, moveColumn, editColumns } from './tableColumns'

export type TableCommand =
  | 'format'
  | 'align-left'
  | 'align-center'
  | 'align-right'
  | 'add-row'
  | 'delete-row'
  | 'add-column'
  | 'delete-column'
  | 'move-row-up'
  | 'move-row-down'
  | 'move-column-left'
  | 'move-column-right'

function lineOfTable(view: EditorView, pos: number) {
  const doc = view.state.doc
  const cursorLine = doc.lineAt(pos).number
  let start = cursorLine
  let end = cursorLine
  const isTableLine = (n: number) => doc.line(n).text.includes('|')
  while (start > 1 && isTableLine(start - 1)) start--
  while (end < doc.lines && isTableLine(end + 1)) end++
  const lines: string[] = []
  for (let n = start; n <= end; n++) lines.push(doc.line(n).text)
  const table = parseTableLines(lines)
  if (!table) return null
  return { start, end, lines, table, cursorOffset: cursorLine - start }
}

export function tableAt(view: EditorView) {
  return lineOfTable(view, view.state.selection.main.head)
}

function editRows(table: ParsedTable, command: TableCommand, offset: number) {
  switch (command) {
    case 'add-row': {
      const at = Math.max(0, Math.min(table.rows.length, offset - 1))
      table.rows.splice(
        at,
        0,
        table.header.map(() => ''),
      )
      break
    }
    case 'delete-row': {
      const at = offset - 2
      if (at < 0 || at >= table.rows.length) return false
      table.rows.splice(at, 1)
      break
    }
    case 'move-row-up': {
      const at = offset - 2
      if (at <= 0) return false
      ;[table.rows[at - 1], table.rows[at]] = [
        table.rows[at],
        table.rows[at - 1],
      ]
      break
    }
    case 'move-row-down': {
      const at = offset - 2
      if (at < 0 || at >= table.rows.length - 1) return false
      ;[table.rows[at + 1], table.rows[at]] = [
        table.rows[at],
        table.rows[at + 1],
      ]
      break
    }
  }
  return true
}

function editTable(
  view: EditorView,
  table: ParsedTable,
  command: TableCommand,
  offset: number,
) {
  switch (command) {
    case 'format':
      return true
    case 'align-left':
    case 'align-center':
    case 'align-right':
      return alignColumn(view, table, command)
    case 'move-column-left':
    case 'move-column-right':
      return moveColumn(view, table, command)
    case 'add-column':
    case 'delete-column':
      return editColumns(table, command)
    default:
      return editRows(table, command, offset)
  }
}

function writeTable(
  view: EditorView,
  located: { start: number; end: number; table: ParsedTable },
) {
  const { table } = located
  const formatted = serializeTable(table)
  const doc = view.state.doc
  const from = doc.line(located.start).from
  const to = doc.line(located.end).to
  const oldPos = view.state.selection.main.head
  const oldLine = doc.lineAt(oldPos).number
  const newTargetLine = Math.max(
    located.start,
    Math.min(
      located.start + formatted.length - 1,
      located.start + oldLine - located.start,
    ),
  )
  const column = oldPos - doc.line(oldLine).from
  const newDoc = view.state.update({
    changes: { from, to, insert: formatted.join('\n') },
  }).state
  const newLine = newDoc.doc.line(Math.min(newTargetLine, newDoc.doc.lines))
  const anchor = Math.min(newLine.to, newLine.from + column)
  view.dispatch({
    changes: { from, to, insert: formatted.join('\n') },
    selection: { anchor },
    userEvent: 'input',
  })
}

export function applyTableCommand(view: EditorView, command: TableCommand) {
  const located = lineOfTable(view, view.state.selection.main.head)
  if (!located) return false
  if (!editTable(view, located.table, command, located.cursorOffset))
    return false
  writeTable(view, located)
  return true
}
