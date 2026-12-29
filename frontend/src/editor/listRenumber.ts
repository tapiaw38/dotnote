import { type EditorState } from '@codemirror/state'
import {
  indentation,
  type List,
  type ListIndex,
  type ListItem,
} from './listIndex'

export type Direction = 1 | -1

export type Change = { from: number; to?: number; insert: string }

type Move = { line: number; restart: boolean }

type Source = { line: number; start: number | undefined }

const startOf = (list: List | null) => {
  const digits = list?.items[0]?.mark?.digits
  return digits === undefined ? undefined : Number(digits)
}

function reindent(state: EditorState, number: number, delta: number): Change[] {
  const line = state.doc.line(number)
  const { prefix, space, columns } = indentation(line.text)
  if (prefix + space.length >= line.length) return []
  const from = line.from + prefix
  return [
    {
      from,
      to: from + space.length,
      insert: ' '.repeat(Math.max(0, columns + delta)),
    },
  ]
}

function renumberItem(
  state: EditorState,
  item: ListItem,
  next: number,
  indent = 0,
) {
  const changes: Change[] = indent ? reindent(state, item.line, indent) : []
  const digits = String(next)
  let shift = indent
  if (item.mark && item.mark.digits !== digits) {
    changes.push({
      from: item.mark.from,
      to: item.mark.to,
      insert: digits + item.mark.delimiter,
    })
    shift += digits.length - item.mark.digits.length
  }
  if (shift)
    for (let row = item.line + 1; row <= item.lastLine; row++)
      changes.push(...reindent(state, row, shift))
  return changes
}

export function plan(
  state: EditorState,
  items: ListItem[],
  direction: Direction,
) {
  const selected = new Set(items)
  const unmoved = new Map<ListItem, ListItem | null>()
  const moves: Move[] = []
  const sources: Source[] = []
  const changes: Change[] = []

  for (const item of items) {
    const previous =
      item.previous && unmoved.has(item.previous)
        ? unmoved.get(item.previous)!
        : item.previous
    const target = direction === 1 ? previous : item.parent
    if (!target) continue
    unmoved.set(item, previous)
    const delta =
      (direction === 1 ? target.content : target.column) - item.column
    const stayed = direction === 1 ? target : previous
    if (stayed) sources.push({ line: stayed.line, start: startOf(stayed.list) })
    moves.push({ line: item.line, restart: !item.sublist })
    for (const change of renumberItem(state, item, 1, delta))
      changes.push(change)
    const follower = item.next
    if (
      direction === -1 &&
      follower &&
      !selected.has(follower) &&
      !item.sublist
    )
      for (const change of renumberItem(state, follower, 1))
        changes.push(change)
  }
  return { moves, sources, changes }
}

export function renumbering(
  state: EditorState,
  index: ListIndex,
  { moves, sources }: ReturnType<typeof plan>,
) {
  const targets = new Map<List, number>()
  const movedLines = new Set(moves.map((move) => move.line))
  const add = (list: List, start = 1) => {
    if (list.ordered && !targets.has(list)) targets.set(list, start)
  }
  for (const source of sources) {
    const item = index.itemAtLine(source.line)
    if (item) add(item.list, source.start)
  }
  for (const move of moves) {
    const item = index.itemAtLine(move.line)
    if (!item) continue
    const first = item.list.items[0]!
    add(item.list, movedLines.has(first.line) ? 1 : startOf(item.list))
    if (item.sublist)
      add(item.sublist, move.restart ? 1 : startOf(item.sublist))
  }
  const changes: Change[] = []
  for (const [list, start] of targets)
    list.items.forEach((item, position) => {
      for (const change of renumberItem(state, item, start + position))
        changes.push(change)
    })
  return changes
}
