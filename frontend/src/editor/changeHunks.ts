import type { ChangeHunk, LineChanges } from './editor.types'

export function changeHunks({ added, removed }: LineChanges): ChangeHunk[] {
  const hunks: ChangeHunk[] = []
  const events = [
    ...removed.map((block) => ({ at: block.at, lines: block.lines })),
    ...added.map((at) => ({ at, lines: null })),
  ].sort((a, b) => a.at - b.at || Number(!a.lines) - Number(!b.lines))
  let end = -1
  for (const { at, lines } of events) {
    let hunk = hunks.at(-1)
    if (!hunk || at > end) {
      hunk = { at, added: [], removed: [] }
      hunks.push(hunk)
    }
    if (lines) hunk.removed.push({ at, lines })
    else hunk.added.push(at)
    end = lines ? at : at + 1
  }
  return hunks
}
