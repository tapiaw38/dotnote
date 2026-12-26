import { changeHunks } from '../editor/changeHunks'
import type { ChangeHunk } from '../editor/editor.types'
import { diffLines } from '../editor/lineDiff'
import type {
  ProposalDiffBlock,
  ProposalDiffKind,
  ProposalDiffSection,
} from '../types/agent'

const contextLines = 2

const hunkEnd = ({ at, added, removed }: ChangeHunk) =>
  Math.max(at, (added.at(-1) ?? -1) + 1, removed.at(-1)?.at ?? at)

function wholeText(
  kind: ProposalDiffKind,
  text: string,
): ProposalDiffSection[] {
  return text ? [{ line: 1, blocks: [{ kind, text: `${text}\n` }] }] : []
}

function sectionRanges(hunks: ChangeHunk[], lineCount: number) {
  const ranges: { from: number; to: number }[] = []
  for (const hunk of hunks) {
    const from = Math.max(hunk.at - contextLines, 0)
    const to = Math.min(hunkEnd(hunk) + contextLines, lineCount)
    const last = ranges.at(-1)
    if (last && from <= last.to) last.to = to
    else ranges.push({ from, to })
  }
  return ranges
}

export function proposalDiff(
  before: string,
  after: string,
): ProposalDiffSection[] {
  if (!before) return wholeText('added', after)
  if (!after) return wholeText('removed', before)
  const lines = after.split('\n')
  const changes = diffLines(before, after)
  const added = new Set(changes.added)
  const removed = new Map(
    changes.removed.map((block) => [block.at, block.lines]),
  )

  return sectionRanges(changeHunks(changes), lines.length).map(
    ({ from, to }) => {
      const groups: { kind: ProposalDiffKind; lines: string[] }[] = []
      const push = (kind: ProposalDiffKind, line: string) => {
        const last = groups.at(-1)
        if (last?.kind === kind) last.lines.push(line)
        else groups.push({ kind, lines: [line] })
      }
      for (let index = from; index <= to; index++) {
        for (const line of removed.get(index) ?? []) push('removed', line)
        if (index < to) push(added.has(index) ? 'added' : 'same', lines[index])
      }
      const blocks: ProposalDiffBlock[] = groups.map((group) => ({
        kind: group.kind,
        text: `${group.lines.join('\n')}\n`,
      }))
      return { line: from + 1, blocks }
    },
  )
}
