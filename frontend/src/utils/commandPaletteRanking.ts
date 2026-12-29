import type { PaletteEntry } from '../components/modals/CommandPalette.types'
import { quickMatch } from './fuzzy'

const groupOrder: [string, string][] = [
  ['commands', 'Commands'],
  ['notes', 'Notes'],
  ['notebooks', 'Notebooks'],
  ['tags', 'Tags'],
  ['statuses', 'Statuses'],
  ['themes', 'Themes'],
  ['headings', 'Headings'],
  ['todos', 'To-dos'],
]

export function rankSource(entries: PaletteEntry[], text: string) {
  return text
    ? quickMatch(entries, text, 40, (entry) => entry.path)
    : entries.slice(0, 40)
}

export function rankAllSources(
  providers: Record<string, PaletteEntry[]>,
  text: string,
) {
  const groups: PaletteEntry[] = []
  for (const [key, label] of groupOrder) {
    const matches = quickMatch(providers[key] ?? [], text, 8) as PaletteEntry[]
    for (const match of matches) {
      match.group = label
      groups.push(match)
    }
  }
  return groups
}
