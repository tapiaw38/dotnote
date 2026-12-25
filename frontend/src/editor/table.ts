import type { EditorView } from '@codemirror/view'

export type TableAlign = 'left' | 'center' | 'right' | null
export type ParsedTable = {
  header: string[]
  aligns: TableAlign[]
  rows: string[][]
}

export function visualWidth(value: string) {
  let width = 0
  for (const ch of Array.from(value)) {
    const code = ch.codePointAt(0) ?? 0
    if (code === 0) continue
    if (/\p{Mark}/u.test(ch)) continue
    if (
      (code >= 0x1100 && code <= 0x115f) ||
      (code >= 0x2e80 && code <= 0xa4cf) ||
      (code >= 0xac00 && code <= 0xd7a3) ||
      (code >= 0xf900 && code <= 0xfaff) ||
      (code >= 0xfe10 && code <= 0xfe19) ||
      (code >= 0xff00 && code <= 0xff60) ||
      (code >= 0xffe0 && code <= 0xffe6) ||
      (code >= 0x1f300 && code <= 0x1faff) ||
      (code >= 0x20000 && code <= 0x3fffd) ||
      /\p{Extended_Pictographic}/u.test(ch)
    ) {
      width += 2
    } else {
      width += 1
    }
  }
  return width
}

function splitRow(line: string): string[] {
  let text = line.trim()
  if (text.startsWith('|')) text = text.slice(1)
  if (text.endsWith('|')) text = text.slice(0, -1)
  return text.split('|').map((cell) => cell.trim())
}

function isSeparator(line: string) {
  const cells = splitRow(line)
  return (
    cells.length > 0 &&
    cells.every((cell) => /^:?-{1,}:?$/.test(cell.replace(/\s+/g, '')))
  )
}

function alignOf(cell: string): TableAlign {
  const value = cell.replace(/\s+/g, '')
  const left = value.startsWith(':')
  const right = value.endsWith(':')
  if (left && right) return 'center'
  if (right) return 'right'
  if (left) return 'left'
  return null
}

export function parseTableLines(lines: string[]): ParsedTable | null {
  if (lines.length < 2 || !isSeparator(lines[1])) return null
  const header = splitRow(lines[0])
  const aligns = splitRow(lines[1]).map(alignOf)
  while (aligns.length < header.length) aligns.push(null)
  const rows = lines.slice(2).map(splitRow)
  for (const row of rows) while (row.length < header.length) row.push('')
  return { header, aligns, rows }
}

function pad(value: string, width: number, align: TableAlign) {
  const padBy = Math.max(0, width - visualWidth(value))
  if (align === 'right') return ' '.repeat(padBy) + value
  if (align === 'center') {
    const left = Math.floor(padBy / 2)
    return ' '.repeat(left) + value + ' '.repeat(padBy - left)
  }
  return value + ' '.repeat(padBy)
}

function separatorCell(width: number, align: TableAlign) {
  const w = Math.max(3, width)
  if (align === 'left') return ':' + '-'.repeat(w - 1)
  if (align === 'right') return '-'.repeat(w - 1) + ':'
  if (align === 'center') return ':' + '-'.repeat(Math.max(1, w - 2)) + ':'
  return '-'.repeat(w)
}

export function serializeTable(table: ParsedTable): string[] {
  const columns = Math.max(
    table.header.length,
    ...(table.aligns.length ? [table.aligns.length] : []),
    ...table.rows.map((row) => row.length),
  )
  const header = [...table.header]
  const aligns = [...table.aligns]
  while (header.length < columns) header.push('')
  while (aligns.length < columns) aligns.push(null)
  const rows = table.rows.map((row) => {
    const next = [...row]
    while (next.length < columns) next.push('')
    return next
  })
  const widths = Array.from({ length: columns }, (_, col) => {
    let width = Math.max(3, visualWidth(header[col] ?? ''))
    for (const row of rows) width = Math.max(width, visualWidth(row[col] ?? ''))
    for (let i = 0; i < 1; i++)
      width = Math.max(width, separatorCell(width, aligns[col]).length)
    return width
  })
  const renderRow = (cells: string[]) =>
    '| ' +
    cells.map((cell, col) => pad(cell, widths[col], aligns[col])).join(' | ') +
    ' |'
  const separator =
    '| ' +
    widths
      .map((width, col) => separatorCell(width, aligns[col]).padEnd(width))
      .join(' | ') +
    ' |'
  return [renderRow(header), separator, ...rows.map(renderRow)]
}

export function formatTable(lines: string[]): string[] {
  const table = parseTableLines(lines)
  return table ? serializeTable(table) : lines
}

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

export function applyTableCommand(view: EditorView, command: TableCommand) {
  const located = lineOfTable(view, view.state.selection.main.head)
  if (!located) return false
  let { table } = located
  const offset = located.cursorOffset
  switch (command) {
    case 'format':
      break
    case 'align-left':
    case 'align-center':
    case 'align-right': {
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
      break
    }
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
    case 'move-column-left':
    case 'move-column-right': {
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
      break
    }
  }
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
  return true
}
