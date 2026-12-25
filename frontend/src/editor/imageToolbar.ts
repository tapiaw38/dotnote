import { StateField, type EditorState } from '@codemirror/state'
import { EditorView, showTooltip, type Tooltip } from '@codemirror/view'

type ImageHit = { from: number; to: number; alt: string; url: string }
const imagePattern = /!\[([^\]]*)\]\(([^)\s]+)\)/g

function imageAt(state: EditorState): ImageHit | null {
  const head = state.selection.main.head
  const line = state.doc.lineAt(head)
  imagePattern.lastIndex = 0
  for (const match of line.text.matchAll(imagePattern)) {
    const from = line.from + (match.index ?? 0)
    const to = from + match[0].length
    if (head >= from && head <= to) {
      return { from, to, alt: match[1] ?? '', url: match[2] ?? '' }
    }
  }
  return null
}

const presets = [
  { label: 'Auto', width: '' },
  { label: 'Small', width: 'w:240' },
  { label: 'Half', width: 'w:50%' },
  { label: 'Full', width: 'w:100%' },
]

function withSize(alt: string, spec: string) {
  const kept = alt
    .split(/\s+/)
    .filter((token) => token && !/^(?:[wh]:\d{1,4}%?)$/i.test(token))
  if (spec) kept.push(spec)
  return kept.join(' ')
}

export function imageToolbar() {
  function create(view: EditorView) {
    const dom = document.createElement('div')
    dom.className = 'dn-image-toolbar'
    dom.setAttribute('role', 'toolbar')
    dom.setAttribute('aria-label', 'Image size')
    dom.addEventListener('mousedown', (event) => event.preventDefault())
    for (const preset of presets) {
      const button = document.createElement('button')
      button.type = 'button'
      button.textContent = preset.label
      button.title = `Image size: ${preset.label}`
      button.addEventListener('click', () => {
        const hit = imageAt(view.state)
        if (!hit) return
        const alt = withSize(hit.alt, preset.width)
        const replacement = `![${alt}](${hit.url})`
        view.dispatch({
          changes: { from: hit.from, to: hit.to, insert: replacement },
          selection: { anchor: hit.from + replacement.length },
          userEvent: 'input',
        })
        view.focus()
      })
      dom.append(button)
    }
    return { dom }
  }
  function tooltip(state: EditorState): Tooltip | null {
    const hit = imageAt(state)
    if (!hit) return null
    return { pos: hit.from, above: true, create }
  }
  return StateField.define<Tooltip | null>({
    create: tooltip,
    update(current, tr) {
      if (tr.docChanged || !tr.startState.selection.eq(tr.state.selection)) {
        return tooltip(tr.state)
      }
      return current
    },
    provide: (f) => showTooltip.from(f),
  })
}
