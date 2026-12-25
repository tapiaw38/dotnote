import type { ProposalExcerpt } from '../types/agent'

export function proposalExcerpt(
  before: string,
  after: string,
): ProposalExcerpt {
  const a = before.split('\n')
  const b = after.split('\n')
  let start = 0
  while (start < Math.min(a.length, b.length) && a[start] === b[start]) start++
  let end = 0
  while (
    end < Math.min(a.length, b.length) - start &&
    a[a.length - end - 1] === b[b.length - end - 1]
  )
    end++
  const expandedStart = Math.max(start - 2, 0)
  const skipped = Math.max(0, end - 2)
  const finish = (lines: string[]) =>
    lines.slice(expandedStart, lines.length - skipped).join('\n')
  return { from: expandedStart + 1, before: finish(a), after: finish(b) }
}
