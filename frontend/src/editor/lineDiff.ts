import type { LineChanges, RemovedBlock } from './editor.types'

const maxCells = 4_000_000

function sharedStart(before: string[], after: string[]) {
  let start = 0
  while (
    start < before.length &&
    start < after.length &&
    before[start] === after[start]
  )
    start++
  return start
}

function sharedEnd(before: string[], after: string[], start: number) {
  let end = 0
  while (
    end < before.length - start &&
    end < after.length - start &&
    before[before.length - 1 - end] === after[after.length - 1 - end]
  )
    end++
  return end
}

function commonLengths(before: string[], after: string[]) {
  const width = after.length + 1
  const lengths = new Uint32Array((before.length + 1) * width)
  for (let i = before.length - 1; i >= 0; i--)
    for (let j = after.length - 1; j >= 0; j--)
      lengths[i * width + j] =
        before[i] === after[j]
          ? lengths[(i + 1) * width + j + 1] + 1
          : Math.max(lengths[(i + 1) * width + j], lengths[i * width + j + 1])
  return lengths
}

export function diffLines(previous: string, current: string): LineChanges {
  const oldLines = previous.split('\n')
  const newLines = current.split('\n')
  const start = sharedStart(oldLines, newLines)
  const end = sharedEnd(oldLines, newLines, start)
  const before = oldLines.slice(start, oldLines.length - end)
  const after = newLines.slice(start, newLines.length - end)
  const added: number[] = []
  const removed: RemovedBlock[] = []
  const comparable = before.length * after.length <= maxCells
  const lengths = comparable ? commonLengths(before, after) : null
  const width = after.length + 1
  let i = 0
  let j = 0

  function remove(line: string) {
    const at = start + j
    const last = removed.at(-1)
    if (last?.at === at) last.lines.push(line)
    else removed.push({ at, lines: [line] })
  }

  while (i < before.length || j < after.length) {
    if (lengths && before[i] === after[j]) {
      i++
      j++
    } else if (
      i < before.length &&
      (j === after.length ||
        !lengths ||
        lengths[(i + 1) * width + j] >= lengths[i * width + j + 1])
    ) {
      remove(before[i++])
    } else {
      added.push(start + j++)
    }
  }
  return { added, removed }
}
