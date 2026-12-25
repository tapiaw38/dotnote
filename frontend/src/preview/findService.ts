import type { PreviewFind } from '../types/preview'
type HighlightRegistry = {
  set: (name: string, value: unknown) => void
  delete: (name: string) => void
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
      const text = mark.textContent ?? ''
      mark.replaceWith(document.createTextNode(text))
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
    const needle = query.toLocaleLowerCase()
    if (!needle) return 0
    const walker = document.createTreeWalker(root, NodeFilter.SHOW_TEXT)
    const textNodes: Text[] = []
    for (let node = walker.nextNode(); node; node = walker.nextNode()) {
      if (!(node instanceof Text)) continue
      if (!node.nodeValue?.trim()) continue
      if (node.parentElement?.closest('script, style, .preview-find-bar'))
        continue
      textNodes.push(node)
    }
    if (registry) {
      for (const textNode of textNodes) {
        const value = textNode.nodeValue ?? ''
        const lower = value.toLocaleLowerCase()
        let from = 0
        for (;;) {
          const at = lower.indexOf(needle, from)
          if (at < 0) break
          const range = document.createRange()
          range.setStart(textNode, at)
          range.setEnd(textNode, at + needle.length)
          ranges.push(range)
          from = at + needle.length
        }
      }
    } else {
      for (const textNode of textNodes) {
        const value = textNode.nodeValue ?? ''
        const lower = value.toLocaleLowerCase()
        const positions: number[] = []
        let from = 0
        for (;;) {
          const at = lower.indexOf(needle, from)
          if (at < 0) break
          positions.push(at)
          from = at + needle.length
        }
        if (!positions.length) continue
        const added: HTMLElement[] = new Array(positions.length)
        for (let i = positions.length - 1; i >= 0; i--) {
          const at = positions[i]
          const range = document.createRange()
          range.setStart(textNode, at)
          range.setEnd(textNode, at + needle.length)
          const mark = document.createElement('mark')
          mark.className = 'dn-find-mark'
          mark.appendChild(range.extractContents())
          range.insertNode(mark)
          added[i] = mark
        }
        marks.push(...added)
      }
      ranges = marks.map(() => document.createRange())
    }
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
