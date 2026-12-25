export const uiLocale = 'en-US'

import type { NoteOrder, NoteStatus } from '../types/library'

const statusColors: Record<NoteStatus, string> = {
  Active: '#94a3b8',
  'On hold': '#f5a100',
  Completed: '#10b77f',
  Dropped: '#fb6f84',
}

export function statusColor(status: string) {
  return statusColors[status as NoteStatus] ?? 'var(--muted)'
}

export function tagColor(tag: string) {
  let hue = 0
  for (const char of tag.toLowerCase()) {
    hue = (hue * 31 + (char.codePointAt(0) ?? 0)) % 360
  }
  return `hsl(${hue} 56% 49%)`
}

const relative = new Intl.RelativeTimeFormat(uiLocale, { numeric: 'auto' })

export function listDate(timestamp: number, now = new Date()) {
  const date = new Date(timestamp)
  const day = (value: Date) =>
    Date.UTC(value.getFullYear(), value.getMonth(), value.getDate())
  const delta = Math.round((day(date) - day(now)) / 86400000)
  const elapsed = now.getTime() - date.getTime()
  if (elapsed >= 0 && elapsed < 60_000) return relative.format(0, 'second')
  if (elapsed > 0 && elapsed < 3_600_000) {
    return relative.format(-Math.floor(elapsed / 60_000), 'minute')
  }
  if (elapsed > 0 && elapsed < 86_400_000) {
    return relative.format(-Math.floor(elapsed / 3_600_000), 'hour')
  }
  if (Math.abs(delta) < 7) return relative.format(delta, 'day')
  return date.toLocaleDateString(uiLocale, {
    month: 'short',
    day: 'numeric',
    ...(date.getFullYear() !== now.getFullYear() && { year: 'numeric' }),
  })
}

export function noteExcerpt(body: string) {
  return body.replace(/\s+/g, ' ').trim() || 'No content yet'
}

export function sortSummary(order: NoteOrder) {
  if (order === 'manual') return 'Manual'
  const [field, direction] = order.split('-')
  if (field === 'title') return direction === 'asc' ? 'Title A–Z' : 'Title Z–A'
  return `Date ${field === 'created' ? 'Created' : 'Updated'} ${direction === 'desc' ? '↓' : '↑'}`
}
