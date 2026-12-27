import { ensureSyntaxTree } from '@codemirror/language'
import type { EditorState } from '@codemirror/state'
import { quoteMarkers } from './listRegion'

const parseBudget = 10_000
const tabWidth = 4
const orderedMark = /^(\d{1,9})([.)])$/
const opaqueBlocks = /^(FencedCode|CodeBlock|Table)$/

export type ListItem = {
  from: number
  to: number
  line: number
  lastLine: number
  column: number
  content: number
  list: List
  previous: ListItem | null
  next: ListItem | null
  parent: ListItem | null
  mark: { from: number; to: number; digits: string; delimiter: string } | null
  sublist: List | null
}

export type List = {
  ordered: boolean
  parent: ListItem | null
  items: ListItem[]
}

export const quotePrefix = (text: string) => quoteMarkers.exec(text)![0].length

export function width(space: string) {
  let columns = 0
  for (const char of space)
    columns += char === '\t' ? tabWidth - (columns % tabWidth) : 1
  return columns
}

export function indentation(text: string) {
  const prefix = quotePrefix(text)
  const space = /^[ \t]*/.exec(text.slice(prefix))![0]
  return { prefix, space, columns: width(space) }
}

export function listIndex(state: EditorState) {
  const tree = ensureSyntaxTree(state, state.doc.length, parseBudget)
  if (!tree) return null
  const items: ListItem[] = []
  const lists: List[] = []
  const open: ListItem[] = []
  const nesting: List[] = []
  const opaque: { from: number; to: number }[] = []

  const readItem = (from: number, to: number) => {
    const line = state.doc.lineAt(from)
    const column = width(
      line.text.slice(quotePrefix(line.text), from - line.from),
    )
    const [, mark = '', gap = ''] = /^(\S+)([ \t]*)/.exec(
      state.sliceDoc(from, line.to),
    )!
    const spaces = gap.length >= 1 && gap.length <= 4 ? gap.length : 1
    const number = orderedMark.exec(mark)
    const list = nesting[nesting.length - 1]!
    const item: ListItem = {
      from,
      to,
      line: line.number,
      lastLine: state.doc.lineAt(to).number,
      column,
      content: column + mark.length + spaces,
      list,
      previous: list.items[list.items.length - 1] ?? null,
      next: null,
      parent: list.parent,
      mark: number
        ? {
            from,
            to: from + mark.length,
            digits: number[1]!,
            delimiter: number[2]!,
          }
        : null,
      sublist: null,
    }
    if (item.previous) item.previous.next = item
    list.items.push(item)
    items.push(item)
    return item
  }

  tree.iterate({
    enter(node) {
      if (node.name === 'BulletList' || node.name === 'OrderedList') {
        const parent = open[open.length - 1] ?? null
        const list = {
          ordered: node.name === 'OrderedList',
          parent,
          items: [],
        }
        if (parent && list.ordered) parent.sublist ??= list
        lists.push(list)
        nesting.push(list)
      } else if (node.name === 'ListItem') {
        open.push(readItem(node.from, node.to))
      } else if (opaqueBlocks.test(node.name)) {
        opaque.push({ from: node.from, to: node.to })
      }
    },
    leave(node) {
      if (node.name === 'BulletList' || node.name === 'OrderedList')
        nesting.pop()
      else if (node.name === 'ListItem') open.pop()
    },
  })

  const byLine = new Map<number, ListItem>()
  for (const item of items)
    for (let line = item.line; line <= item.lastLine; line++)
      byLine.set(line, item)

  function itemAtLine(number: number) {
    const item = byLine.get(number)
    if (!item) return null
    const line = state.doc.line(number)
    const { prefix, space } = indentation(line.text)
    const at = line.from + prefix + space.length
    if (at >= line.to || at < item.from) return null
    let low = 0
    let high = opaque.length - 1
    while (low <= high) {
      const middle = (low + high) >> 1
      const block = opaque[middle]!
      if (at < block.from) high = middle - 1
      else if (at >= block.to) low = middle + 1
      else return block.from > item.from ? null : item
    }
    return item
  }

  return { itemAtLine }
}

export type ListIndex = NonNullable<ReturnType<typeof listIndex>>
