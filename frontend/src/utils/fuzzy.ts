import type { QuickEntry } from '../types/library'
import type { FuzzyMatch } from '../types/match'

function foldAccents(text: string) {
  return text
    .normalize('NFD')
    .replace(/\p{Mark}/gu, '')
    .toLocaleLowerCase()
}

export function fuzzyMatch(text: string, query: string): FuzzyMatch | null {
  const target = [...text.toLocaleLowerCase()]
  const needle = [...query.toLocaleLowerCase().replace(/\s+/g, '')]
  if (!needle.length) return { score: 0, matched: [] }

  const flat = target.join('')
  const run = flat.indexOf(needle.join(''))
  if (run >= 0) {
    const start = [...flat.slice(0, run)].length
    return {
      score: start,
      matched: needle.map((_, offset) => start + offset),
    }
  }

  const matched: number[] = []
  let position = 0
  for (const char of needle) {
    position = target.indexOf(char, position)
    if (position < 0) return null
    matched.push(position)
    position += 1
  }
  return { score: 100 + matched[matched.length - 1], matched }
}

export function quickMatch<T extends QuickEntry>(
  entries: T[],
  query: string,
  limit = 20,
): T[] {
  const words = foldAccents(query.trim()).split(/\s+/).filter(Boolean)

  function score(label: string) {
    const target = foldAccents(label)
    let total = 0
    for (const word of words) {
      const hit = fuzzyMatch(target, word)
      if (!hit) return Infinity
      if (hit.score < 100) {
        total += hit.score === 0 ? 0 : 10 + Math.min(hit.score, 30)
      } else {
        total += 50 + Math.min(hit.score - 100 + 1, 100)
      }
    }
    return total
  }

  return entries
    .map((entry) => ({ entry, score: score(entry.label) }))
    .filter((match) => Number.isFinite(match.score))
    .sort((a, b) => a.score - b.score)
    .slice(0, limit)
    .map((match) => match.entry)
}
