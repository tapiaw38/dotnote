import type { Note } from '../types/library'

export function countBy<Key>(keys: Key[]) {
  const counts = new Map<Key, number>()
  for (const key of keys) counts.set(key, (counts.get(key) ?? 0) + 1)
  return counts
}

export const statusCountsOf = (notes: Note[]) =>
  countBy(notes.map((note) => note.status))

export const tagCountsOf = (notes: Note[]) =>
  [...countBy(notes.flatMap((note) => [...new Set(note.tags)]))].sort(
    ([a], [b]) => a.localeCompare(b),
  )
