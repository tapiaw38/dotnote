import type { SearchTerm, TextPart } from '../types/library'

const ascii = /^[\x00-\x7f]*$/
const leadLength = 16
const excerptLength = 200
const clusters = new Intl.Segmenter()

const fold = (text: string) =>
  text.normalize('NFKC').toLowerCase().replaceAll('ς', 'σ')

function foldWithOffsets(text: string) {
  if (ascii.test(text))
    return {
      folded: text.toLowerCase(),
      start: (at: number) => at,
      end: (at: number) => at + 1,
    }
  let folded = ''
  const starts: number[] = []
  const ends: number[] = []
  for (const { segment, index } of clusters.segment(text)) {
    const piece = fold(segment)
    folded += piece
    for (let unit = 0; unit < piece.length; unit++) {
      starts.push(index)
      ends.push(index + segment.length)
    }
  }
  return {
    folded,
    start: (at: number) => starts[at],
    end: (at: number) => ends[at],
  }
}

function matchRanges(text: string, needles: string[]) {
  const sought = needles.map(fold).filter(Boolean)
  const whole = fold(text)
  if (!sought.some((needle) => whole.includes(needle))) return []
  const { folded, start, end } = foldWithOffsets(text)
  const ranges: [number, number][] = []
  for (const needle of sought) {
    for (
      let at = folded.indexOf(needle);
      at >= 0;
      at = folded.indexOf(needle, at + needle.length)
    )
      ranges.push([start(at), end(at + needle.length - 1)])
  }
  ranges.sort(([left], [right]) => left - right)
  const merged: [number, number][] = []
  for (const [from, to] of ranges) {
    const last = merged[merged.length - 1]
    if (last && from <= last[1]) last[1] = Math.max(last[1], to)
    else merged.push([from, to])
  }
  return merged
}

export function highlight(text: string, needles: string[]): TextPart[] {
  const parts: TextPart[] = []
  let done = 0
  for (const [from, to] of matchRanges(text, needles)) {
    if (from > done) parts.push({ text: text.slice(done, from), hit: false })
    parts.push({ text: text.slice(from, to), hit: true })
    done = to
  }
  if (done < text.length) parts.push({ text: text.slice(done), hit: false })
  return parts
}

export const titleNeedles = (terms: SearchTerm[]) =>
  terms.map((term) => term.value)

export const bodyNeedles = (terms: SearchTerm[]) =>
  terms.filter((term) => term.field === '').map((term) => term.value)

function firstMatch(body: string, needles: string[]) {
  for (let from = 0; from <= body.length;) {
    const newline = body.indexOf('\n', from)
    const to = newline < 0 ? body.length : newline
    const [range] = matchRanges(body.slice(from, to), needles)
    if (range) return from + range[0]
    from = to + 1
  }
  return -1
}

function excerptStart(body: string, match: number) {
  const from = Math.max(0, match - leadLength)
  if (from === 0) return 0
  const space = body.slice(from, match).search(/\s/)
  if (space >= 0) return from + space + 1
  return /[\udc00-\udfff]/.test(body[from]) ? from - 1 : from
}

export function matchExcerpt(
  body: string,
  needles: string[],
): TextPart[] | null {
  if (!needles.length) return null
  const match = firstMatch(body, needles)
  if (match < 0) return null
  const start = excerptStart(body, match)
  const snippet = body
    .slice(start, match + excerptLength)
    .replace(/\s+/g, ' ')
    .trim()
  return highlight(`${start > 0 ? '…' : ''}${snippet}`, needles)
}
