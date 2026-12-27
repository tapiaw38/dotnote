import { completionStatus } from '@codemirror/autocomplete'
import { isolateHistory } from '@codemirror/commands'
import { Prec, type EditorState } from '@codemirror/state'
import { keymap, type EditorView } from '@codemirror/view'
import {
  indentation,
  listIndex,
  type List,
  type ListIndex,
  type ListItem,
} from './listIndex'
import { afterQuote, listMarker, listRegion } from './listRegion'

const emptyItem = /^[ \t]*(?:[-+*]|\d{1,9}[.)])(?:[ \t]+\[[ xX]\])?[ \t]*$/

type Direction = 1 | -1

type Change = { from: number; to?: number; insert: string }

type Move = { line: number; restart: boolean }

type Source = { line: number; start: number | undefined }

const inOrder = (changes: Change[]) => changes.sort((a, b) => a.from - b.from)

function probe(state: EditorState) {
  const filler = new Map<number, string>()
  const changes: Change[] = []
  let above = ''
  for (let number = 1; number <= state.doc.lines; number++) {
    const line = state.doc.line(number)
    const text = afterQuote(line.text)
    if (
      emptyItem.test(text) &&
      (listMarker.test(above) || /^[ \t]{2,}/.test(above))
    ) {
      const added = /[ \t]$/.test(text) ? 'x' : ' x'
      filler.set(number, added)
      changes.push({ from: line.to, insert: added })
    }
    if (text.trim()) above = text
  }
  const selection = state.changes(changes)
  return {
    filler,
    state: state.update({
      changes,
      selection: state.selection.map(selection, -1),
    }).state,
  }
}

function selectedItems(state: EditorState, index: ListIndex) {
  const found = new Set<ListItem>()
  for (const { from, to } of state.selection.ranges) {
    const last = state.doc.lineAt(to)
    const end = to > from && last.from === to ? last.number - 1 : last.number
    for (let number = state.doc.lineAt(from).number; number <= end; number++) {
      const item = index.itemAtLine(number)
      if (item) found.add(item)
    }
  }
  let covered = -1
  return [...found]
    .sort((a, b) => a.from - b.from)
    .filter((item) => {
      if (item.to <= covered) return false
      covered = item.to
      return true
    })
}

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

function plan(state: EditorState, items: ListItem[], direction: Direction) {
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

function renumbering(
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

function prefixChanges(
  before: EditorState,
  after: EditorState,
  filler: Map<number, string>,
) {
  const changes: Required<Change>[] = []
  for (let number = 1; number <= before.doc.lines; number++) {
    const line = before.doc.line(number)
    const added = filler.get(number)?.length ?? 0
    const probed = after.doc.line(number).text
    const next = probed.slice(0, probed.length - added)
    if (next === line.text) continue
    let same = 0
    while (
      same < next.length &&
      same < line.length &&
      next[next.length - 1 - same] === line.text[line.length - 1 - same]
    )
      same++
    changes.push({
      from: line.from,
      to: line.to - same,
      insert: next.slice(0, next.length - same),
    })
  }
  return changes
}

export function moveListItems(view: EditorView, direction: Direction) {
  const region = listRegion(view.state)
  if (!region) return false
  const probed = probe(region.state)
  const index = listIndex(probed.state)
  if (!index) return true
  const items = selectedItems(probed.state, index)
  if (!items.length) return false
  const planned = plan(probed.state, items, direction)
  if (!planned.moves.length) return true
  const shifted = probed.state.update({
    changes: inOrder(planned.changes),
  }).state
  const reread = listIndex(shifted)
  if (!reread) return true
  const renumbered = shifted.update({
    changes: inOrder(renumbering(shifted, reread, planned)),
  }).state
  const changes = view.state.changes(
    prefixChanges(region.state, renumbered, probed.filler).map((change) => ({
      insert: change.insert,
      from: change.from + region.offset,
      to: change.to + region.offset,
    })),
  )
  view.dispatch({
    changes,
    selection: view.state.selection.map(changes, 1),
    annotations: isolateHistory.of('full'),
    scrollIntoView: true,
    userEvent: 'input.indent',
  })
  return true
}

export function listKeys(typing: (view: EditorView) => boolean) {
  const move = (direction: Direction) => (view: EditorView) =>
    !view.state.readOnly &&
    typing(view) &&
    completionStatus(view.state) !== 'active' &&
    moveListItems(view, direction)
  return Prec.high(keymap.of([{ key: 'Tab', run: move(1), shift: move(-1) }]))
}
