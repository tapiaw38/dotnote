import type { NoteLinkTarget } from '../types/noteLinks'
const noteLink =
  /^dotnote:(?:\/\/)?([0-9a-f]{8}(?:-[0-9a-f]{4}){3}-[0-9a-f]{12})\/?(?:#([\p{L}\p{N}_-]+))?$/iu

export function parseNoteLink(url: string): NoteLinkTarget | null {
  if (new TextEncoder().encode(url).length > 8192) return null
  let decoded: string
  try {
    decoded = decodeURIComponent(url)
  } catch {
    return null
  }
  const match = noteLink.exec(decoded)
  if (!match) return null
  const fragment = match[2] ?? ''
  const lines = /^L(\d+)(?:-L(\d+))?$/i.exec(fragment)
  if (lines) {
    const from = Number(lines[1])
    const to = lines[2] ? Number(lines[2]) : from
    return { id: match[1].toLowerCase(), anchor: '', lines: { from, to } }
  }
  return { id: match[1].toLowerCase(), anchor: fragment }
}

export function noteLinkText(
  note: { id: string; title: string },
  heading?: { id: string; text: string } | null,
) {
  const label = (
    heading
      ? `${note.title || 'Untitled note'} › ${heading.text}`
      : note.title || 'Untitled note'
  )
    .replace(/[\r\n]+/g, ' ')
    .replace(/[\\[\]]/g, '\\$&')
  return `[${label}](dotnote:${note.id}${heading ? `#${heading.id}` : ''})`
}
