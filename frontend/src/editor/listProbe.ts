import { type EditorState } from '@codemirror/state'
import { type ListIndex, type ListItem } from './listIndex'
import { afterQuote, listMarker } from './listRegion'
import { type Change } from './listRenumber'

const emptyItem = /^[ \t]*(?:[-+*]|\d{1,9}[.)])(?:[ \t]+\[[ xX]\])?[ \t]*$/

export function probe(state: EditorState) {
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

export function selectedItems(state: EditorState, index: ListIndex) {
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

export function prefixChanges(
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
