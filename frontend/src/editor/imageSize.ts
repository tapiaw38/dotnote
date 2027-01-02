import { isolateHistory } from '@codemirror/commands'
import { syntaxTree } from '@codemirror/language'
import type { EditorState } from '@codemirror/state'
import type { EditorView } from '@codemirror/view'

export function withSize(alt: string, spec: string) {
  const kept = alt
    .split(/\s+/)
    .filter((token) => token && !/^(?:[wh]:\d{1,4}%?)$/i.test(token))
  if (spec) kept.push(spec)
  return kept.join(' ')
}

export function imageAtPosition(state: EditorState, pos: number) {
  const line = state.doc.lineAt(pos)
  let result: { from: number; to: number; raw: string; alt: string } | null =
    null
  syntaxTree(state).iterate({
    from: line.from,
    to: line.to,
    enter(node) {
      if (node.name !== 'Image' || node.from > pos || node.to < pos) return
      const raw = state.doc.sliceString(node.from, node.to)
      const match = /^!\[((?:\\.|[^\]])*)\]\(/.exec(raw)
      if (match) result = { from: node.from, to: node.to, raw, alt: match[1] }
      return false
    },
  })
  return result as { from: number; to: number; raw: string; alt: string } | null
}

export function imageLinePositions(state: EditorState, pos: number): number[] {
  const line = state.doc.lineAt(pos)
  const positions: number[] = []
  syntaxTree(state).iterate({
    from: line.from,
    to: line.to,
    enter(node) {
      if (node.name !== 'Image' || node.from < line.from || node.to > line.to)
        return
      positions.push(node.from)
      return false
    },
  })
  return positions
}

export function imageAtWidget(
  view: EditorView,
  widget: HTMLElement,
  ordinal: number,
  expected: string,
): { from: number; to: number; raw: string; alt: string } | null {
  if (!widget.isConnected) return null
  let pos: number
  try {
    pos = view.posAtDOM(widget)
  } catch {
    return null
  }
  const from = imageLinePositions(view.state, pos)[ordinal]
  if (from === undefined) return null
  const result = imageAtPosition(view.state, from)
  return result?.from === from && result.raw === expected ? result : null
}

export function resizeImage(
  view: EditorView,
  widget: HTMLElement,
  ordinal: number,
  expected: string,
  width: string,
) {
  if (view.state.readOnly) return false
  const hit = imageAtWidget(view, widget, ordinal, expected)
  if (!hit) return false
  const replacement = `![${withSize(hit.alt, width)}]${hit.raw.slice(hit.alt.length + 3)}`
  if (replacement !== hit.raw)
    view.dispatch({
      changes: { from: hit.from, to: hit.to, insert: replacement },
      userEvent: 'input',
      annotations: isolateHistory.of('full'),
    })
  return true
}

const sizeToken = /^([wh]):(\d{1,4}%?)$/i

export function parseImageAlt(raw: string): {
  alt: string
  width: string
  height: string
} {
  const kept: string[] = []
  let width = ''
  let height = ''
  for (const token of raw.split(/\s+/).filter(Boolean)) {
    const match = sizeToken.exec(token)
    if (!match) {
      kept.push(token)
      continue
    }
    if (match[1].toLowerCase() === 'w' && !width) width = match[2]
    else if (match[1].toLowerCase() === 'h' && !height) height = match[2]
  }
  return { alt: kept.join(' '), width, height }
}

const percent = (spec: string) => spec.endsWith('%')

export function applyImageSize(img: HTMLImageElement, width = '', height = '') {
  const high = percent(height) ? '' : height
  if (width) {
    img.style.width = percent(width) ? width : `${width}px`
    if (!high) return
    if (percent(width)) img.style.height = `${high}px`
    else img.style.aspectRatio = `${width} / ${high}`
    return
  }
  if (!high) return
  const fromRatio = () => {
    if (!img.naturalWidth || !img.naturalHeight) return
    img.style.width = `calc(${high}px * ${img.naturalWidth} / ${img.naturalHeight})`
  }
  if (img.complete && img.naturalWidth) fromRatio()
  else img.addEventListener('load', fromRatio, { once: true })
}

export function sizeRenderedImages(root: Element) {
  for (const img of root.querySelectorAll('img')) {
    const width =
      img.getAttribute('width') ||
      (percent(img.style.width) ? img.style.width : '')
    const height = img.getAttribute('height') || ''
    if (width || height) applyImageSize(img, width, height)
  }
}
