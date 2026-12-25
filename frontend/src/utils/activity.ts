import type { HeatmapCell } from '../types/activity'
import type { DayActivity } from '../types/library'

export function dayKey(date: Date) {
  const y = date.getFullYear()
  const m = String(date.getMonth() + 1).padStart(2, '0')
  const d = String(date.getDate()).padStart(2, '0')
  return `${y}-${m}-${d}`
}

export function addDays(date: Date, days: number) {
  return new Date(date.getFullYear(), date.getMonth(), date.getDate() + days)
}

export function buildHeatmap(
  activity: Record<string, DayActivity> | undefined,
  today = new Date(),
  weeks = 52,
): HeatmapCell[][] {
  const columns: HeatmapCell[][] = []
  const start = addDays(today, -(weeks * 7 - 1))
  for (let week = 0; week < weeks; week++) {
    const column: HeatmapCell[] = []
    for (let day = 0; day < 7; day++) {
      const date = addDays(start, week * 7 + day)
      const key = dayKey(date)
      const entry = activity?.[key] ?? { created: 0, edited: 0 }
      column.push({
        date: key,
        created: entry.created ?? 0,
        edited: entry.edited ?? 0,
        total: (entry.created ?? 0) + (entry.edited ?? 0),
      })
    }
    columns.push(column)
  }
  return columns
}

export function activityStreaks(
  activity: Record<string, DayActivity> | undefined,
  today = new Date(),
) {
  const active = new Set<string>()
  for (const [date, entry] of Object.entries(activity ?? {})) {
    if ((entry.created ?? 0) + (entry.edited ?? 0) > 0) active.add(date)
  }
  let longest = 0
  let run = 0
  let previous = ''
  for (const date of [...active].sort()) {
    if (
      previous &&
      dayKey(addDays(new Date(`${previous}T00:00:00`), 1)) === date
    ) {
      run++
    } else {
      run = 1
    }
    longest = Math.max(longest, run)
    previous = date
  }
  let current = 0
  let cursor = active.has(dayKey(today)) ? today : addDays(today, -1)
  while (active.has(dayKey(cursor))) {
    current++
    cursor = addDays(cursor, -1)
  }
  return { current, longest }
}
