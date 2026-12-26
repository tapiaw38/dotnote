import type { PreviewFind } from '../types/preview'
type HighlightRegistry = {
  set: (name: string, value: unknown) => void
  delete: (name: string) => void
}

type TextRun = { value: string; nodes: { node: Text; start: number }[] }

function collectRuns(root: HTMLElement) {
  const runs: TextRun[] = []
  let line: Element | null = null
  const walker = document.createTreeWalker(root, NodeFilter.SHOW_TEXT)
  for (let node = walker.nextNode(); node; node = walker.nextNode()) {
    if (!(node instanceof Text) || !node.nodeValue) continue
    if (node.parentElement?.closest('script, style, .preview-find-bar'))
      continue
    const row = node.parentElement?.closest('.md-code-row') ?? null
    const previous = runs[runs.length - 1]
    if (row && row === line && previous) {
      previous.nodes.push({ node, start: previous.value.length })
      previous.value += node.nodeValue
    } else if (row || node.nodeValue.trim()) {
      runs.push({ value: node.nodeValue, nodes: [{ node, start: 0 }] })
    }
    line = row
  }
  return runs
}

function rangeIn({ nodes }: TextRun, from: number, to: number) {
  const range = document.createRange()
  const first = [...nodes].reverse().find(({ start }) => start <= from)
  const last = [...nodes].reverse().find(({ start }) => start < to)
  if (first) range.setStart(first.node, from - first.start)
  if (last) range.setEnd(last.node, to - last.start)
  return range
}

function literalPattern(query: string) {
  return new RegExp(query.replace(/[\\^$.*+?()[\]{}|/]/g, '\\$&'), 'giu')
}

function matchesIn(value: string, pattern: RegExp) {
  return [...value.matchAll(pattern)].map(({ index, 0: text }) => ({
    from: index,
    to: index + text.length,
  }))
}

export function createPreviewFind(root: HTMLElement): PreviewFind {
  let ranges: Range[] = []
  let marks: HTMLElement[] = []
  let index = -1
  const hasHighlight =
    typeof CSS !== 'undefined' &&
    'highlights' in CSS &&
    typeof Highlight !== 'undefined'
  const registry =
    hasHighlight && typeof CSS !== 'undefined'
      ? (CSS as unknown as { highlights: HighlightRegistry }).highlights
      : undefined

  function clear() {
    if (registry) {
      registry.delete('dn-find')
      registry.delete('dn-find-current')
    }
    for (const mark of marks) {
      const parent = mark.parentNode
      if (!parent) continue
      mark.replaceWith(...mark.childNodes)
      parent.normalize()
    }
    marks = []
    ranges = []
    index = -1
  }

  function select(nextIndex: number) {
    if (!ranges.length) {
      index = -1
      return -1
    }
    const count = registry ? ranges.length : marks.length
    index = ((nextIndex % count) + count) % count
    if (registry) {
      registry.set('dn-find', new Highlight(...ranges))
      registry.set('dn-find-current', new Highlight(ranges[index]))
      const node = ranges[index].startContainer
      const element =
        node.nodeType === Node.ELEMENT_NODE
          ? (node as Element)
          : node.parentElement
      const rect = ranges[index].getBoundingClientRect()
      if (rect.width || rect.height) {
        element?.scrollIntoView({ block: 'center', behavior: 'instant' })
      }
    } else {
      for (const mark of marks) mark.classList.remove('current')
      const mark = marks[index]
      mark.classList.add('current')
      mark.scrollIntoView({ block: 'center' })
    }
    return index
  }

  function search(query: string) {
    clear()
    if (!query) return 0
    const pattern = literalPattern(query)
    for (const run of collectRuns(root)) {
      const found = matchesIn(run.value, pattern)
      if (registry) {
        ranges.push(...found.map(({ from, to }) => rangeIn(run, from, to)))
        continue
      }
      const added = found.reverse().map(({ from, to }) => {
        const range = rangeIn(run, from, to)
        const mark = document.createElement('mark')
        mark.className = 'dn-find-mark'
        mark.appendChild(range.extractContents())
        range.insertNode(mark)
        return mark
      })
      marks.push(...added.reverse())
    }
    if (!registry) ranges = marks.map(() => document.createRange())
    if (ranges.length) select(0)
    return ranges.length
  }

  return {
    search,
    next(direction = 1) {
      if (!ranges.length) return -1
      return select(index + direction)
    },
    current: () => index,
    clear,
    usesHighlight: () => hasHighlight,
  }
}
