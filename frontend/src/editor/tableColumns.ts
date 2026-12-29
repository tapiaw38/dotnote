import type { EditorView } from '@codemirror/view'
import { type ParsedTable, splitRow, type TableAlign } from './tableParse'
import { type TableCommand } from './tableCommands'

export function alignColumn(
  view: EditorView,
  table: ParsedTable,
  command: TableCommand,
) {
  const cursor = view.state.selection.main.head
  const line = view.state.doc.lineAt(cursor)
  const relative = line.text.indexOf('|')
  const split = splitRow(line.text)
  const col = Math.max(
    0,
    Math.min(
      split.length - 1,
      line.text
        .slice(0, Math.max(0, cursor - line.from - (relative >= 0 ? 1 : 0)))
        .split('|').length - 1,
    ),
  )
  table.aligns[col] =
    command === 'align-left'
      ? 'left'
      : command === 'align-center'
        ? 'center'
        : 'right'
  return true
}

export function moveColumn(
  view: EditorView,
  table: ParsedTable,
  command: TableCommand,
) {
  const cursor = view.state.selection.main.head
  const line = view.state.doc.lineAt(cursor)
  const rel = cursor - line.from
  const before = line.text.slice(0, rel).split('|').length - 1
  const col = Math.max(0, Math.min(table.header.length - 1, before - 1))
  const target = command === 'move-column-left' ? col - 1 : col + 1
  if (target < 0 || target >= table.header.length) return false
  const swap = (arr: (string | TableAlign)[]) => {
    ;[arr[col], arr[target]] = [arr[target], arr[col]]
  }
  swap(table.header)
  swap(table.aligns)
  for (const row of table.rows) swap(row)
  return true
}

export function editColumns(table: ParsedTable, command: TableCommand) {
  switch (command) {
    case 'add-column': {
      table.header.push('')
      table.aligns.push(null)
      for (const row of table.rows) row.push('')
      break
    }
    case 'delete-column': {
      if (table.header.length <= 1) return false
      const last = table.header.length - 1
      table.header.splice(last, 1)
      table.aligns.splice(last, 1)
      for (const row of table.rows) row.splice(last, 1)
      break
    }
  }
  return true
}
