import { markdownLanguage } from '@codemirror/lang-markdown'
import { EditorSelection, EditorState, type Text } from '@codemirror/state'

export const quoteMarkers = /^(?:[ \t]{0,3}>[ \t]?)*/
export const listMarker = /^[ \t]*(?:[-+*]|\d{1,9}[.)])(?=[ \t]|$)/
const fence = /^[ \t]*(`{3,}|~{3,})(.*)$/

export const afterQuote = (text: string) => text.replace(quoteMarkers, '')

function fencedLines(doc: Text) {
  const inside = new Set<number>()
  let open = ''
  let number = 0
  for (const line of doc.iterLines()) {
    number++
    const [, marker, info] = fence.exec(afterQuote(line)) ?? []
    if (open) {
      inside.add(number)
      if (marker?.startsWith(open) && !info?.trim()) open = ''
    } else if (marker) open = marker
  }
  return inside
}

function chunk(doc: Text, first: number, last: number) {
  const fenced = fencedLines(doc)
  const text = (number: number) => afterQuote(doc.line(number).text)
  const blank = (number: number) => !text(number).trim()
  const outside = (number: number) =>
    !blank(number) &&
    !/^[ \t]/.test(text(number)) &&
    !listMarker.test(text(number)) &&
    !fenced.has(number)
  let from = first
  while (from > 1 && (fenced.has(from) || !(outside(from - 1) && blank(from))))
    from--
  let to = last
  while (to < doc.lines && !(outside(to + 1) && blank(to))) to++
  return { from, to }
}

export function listRegion(state: EditorState) {
  const { doc, selection } = state
  const lines = selection.ranges.flatMap(({ from, to }) => [
    doc.lineAt(from).number,
    doc.lineAt(to).number,
  ])
  const { from, to } = chunk(doc, Math.min(...lines), Math.max(...lines))
  const start = doc.line(from).from
  const slice = doc.slice(start, doc.line(to).to)
  let hasList = false
  for (const line of slice.iterLines())
    if (listMarker.test(afterQuote(line))) {
      hasList = true
      break
    }
  if (!hasList) return null
  return {
    offset: start,
    state: EditorState.create({
      doc: slice,
      selection: EditorSelection.create(
        selection.ranges.map((range) =>
          EditorSelection.range(range.anchor - start, range.head - start),
        ),
        selection.mainIndex,
      ),
      extensions: [
        markdownLanguage.extension,
        EditorState.allowMultipleSelections.of(true),
      ],
    }),
  }
}
