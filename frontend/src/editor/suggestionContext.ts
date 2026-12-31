import type { Text } from '@codemirror/state'
import type { SuggestionContext } from './editor.types'

export const suggestionContextLimit = 4 * 1024

const encoder = new TextEncoder()
const size = (value: string) => encoder.encode(value).length

function head(value: string, limit: number) {
  const { read } = encoder.encodeInto(value, new Uint8Array(Math.max(0, limit)))
  return value.slice(0, read)
}

function tail(value: string, limit: number) {
  const chars = Array.from(value)
  let start = chars.length
  let used = 0
  while (start > 0) {
    used += size(chars[start - 1])
    if (used > limit) break
    start--
  }
  return chars.slice(start).join('')
}

function headingBefore(doc: Text, line: number) {
  for (let i = line; i > 0; i--) {
    const match = /^\s{0,3}(#{1,6})\s+(.+?)\s*$/.exec(doc.line(i).text)
    if (match) return match[0]
  }
  return ''
}

export function suggestionContext(
  doc: Text,
  pos: number,
  title = '',
): SuggestionContext {
  const line = doc.lineAt(pos)
  const before = doc.sliceString(line.from, pos)
  const after = doc.sliceString(pos, line.to)
  const noteTitle = head(title, 512)
  const heading = head(headingBefore(doc, line.number), 512)
  const remaining = Math.max(
    0,
    suggestionContextLimit - size(noteTitle + heading + before + after),
  )
  const prefixLimit = Math.floor(remaining * 0.65)
  const suffixLimit = remaining - prefixLimit
  const prefixRaw = doc.sliceString(
    Math.max(0, line.from - prefixLimit),
    line.from,
  )
  const suffixRaw = doc.sliceString(
    line.to,
    Math.min(doc.length, line.to + suffixLimit),
  )
  return {
    title: noteTitle,
    heading,
    before:
      tail(prefixRaw.replace(/^[\udc00-\udfff]/, ''), prefixLimit) + before,
    after: after + head(suffixRaw, suffixLimit),
  }
}

const noteAddress =
  /dotnote:(?:\/\/)?([0-9a-f]{8}(?:-[0-9a-f]{4}){3}-[0-9a-f]{12})/gi
const linkLimit = 20

export function nearbyNoteLinks(doc: Text, pos: number) {
  const cursorLine = doc.lineAt(pos).number
  const found = Array.from(doc.toString().matchAll(noteAddress), (match) => ({
    id: match[1].toLowerCase(),
    distance: Math.abs(doc.lineAt(match.index).number - cursorLine),
  }))
  found.sort((left, right) => left.distance - right.distance)
  return [...new Set(found.map((link) => link.id))].slice(0, linkLimit)
}
