import { StateEffect, StateField, type EditorState } from '@codemirror/state'
import { EditorView, keymap, showTooltip, type Tooltip } from '@codemirror/view'
import { copyText } from './copyLink'
import { format } from './format'
import { formatLines, insertCodeBlock, insertLink } from './selectionActions'

type Action = {
  label: string
  icon: string
  run: (view: EditorView) => void
}

const groups: Action[][] = [
  [
    {
      label: 'Cycle heading level',
      icon: 'M4 9h16M4 15h16M10 3 8 21M16 3l-2 18',
      run: (v) => formatLines(v, 'heading'),
    },
    {
      label: 'Bold',
      icon: 'M6 4h7a4 4 0 0 1 0 8H6zm0 8h8a4 4 0 1 1 0 8H6z',
      run: (v) => format(v, 'bold'),
    },
    {
      label: 'Italic',
      icon: 'M19 4h-9m4 16H5m10-16-6 16',
      run: (v) => format(v, 'italic'),
    },
    {
      label: 'Strikethrough',
      icon: 'M4 12h16M16 6c-2-4-10-3-10 1 0 2 2 3 4 4m4 2c2 1 4 2 4 4 0 4-10 5-12 1',
      run: (v) => format(v, 'strikethrough'),
    },
    {
      label: 'Create link',
      icon: 'M10 14a4 4 0 0 0 6 0l4-4a4 4 0 0 0-6-6l-2 2m2 4a4 4 0 0 0-6 0l-4 4a4 4 0 0 0 6 6l2-2',
      run: insertLink,
    },
  ],
  [
    {
      label: 'Inline code',
      icon: 'm8 6-6 6 6 6m8-12 6 6-6 6',
      run: (v) => format(v, 'code'),
    },
    {
      label: 'Code block',
      icon: 'M5 4h14v16H5zM9 9l-2 3 2 3m6-6 2 3-2 3m-2-7-2 8',
      run: insertCodeBlock,
    },
  ],
  [
    {
      label: 'Bulleted list',
      icon: 'M9 6h12M9 12h12M9 18h12M4 6h.01M4 12h.01M4 18h.01',
      run: (v) => formatLines(v, 'bullet'),
    },
    {
      label: 'Numbered list',
      icon: 'M10 6h11m-11 6h11m-11 6h11M3 4l2-1v5m-2 0h4M3 12c0-2 4-2 4 0 0 1-4 2-4 4h4',
      run: (v) => formatLines(v, 'number'),
    },
    {
      label: 'Task list',
      icon: 'm3 6 2 2 4-4m-6 13 2 2 4-4m3-9h9m-9 11h9',
      run: (v) => formatLines(v, 'task'),
    },
    {
      label: 'Quote',
      icon: 'M10 6H4v6h6v-2c0 4-2 7-5 8m15-12h-6v6h6v-2c0 4-2 7-5 8',
      run: (v) => formatLines(v, 'quote'),
    },
  ],
]

const dismiss = StateEffect.define<null>()

export function selectionToolbar(
  editWithAI?: () => void,
  copyLineLink?: (view: EditorView) => void,
) {
  const handoff: Action[] = [
    {
      label: 'Copy as Markdown',
      icon: 'M9 3h10v14H9zM5 7v14h10',
      run: (view) => {
        const { from, to } = view.state.selection.main
        if (from !== to) copyText(view.state.sliceDoc(from, to))
      },
    },
  ]
  if (copyLineLink)
    handoff.push({
      label: 'Copy link to selected lines',
      icon: 'M10 14a4 4 0 0 0 6 0l4-4a4 4 0 0 0-6-6l-2 2M3 4v16',
      run: copyLineLink,
    })
  if (editWithAI)
    handoff.push({
      label: 'Edit with AI',
      icon: 'M11 2l2.5 7.5L21 12l-7.5 2.5L11 22l-2.5-7.5L1 12l7.5-2.5L11 2zm8 0v6m-3-3h6',
      run: editWithAI,
    })
  const actions = [...groups, handoff]

  function create(view: EditorView) {
    const doc = view.dom.ownerDocument
    const dom = doc.createElement('div')
    dom.className = 'dn-selection-toolbar'
    dom.setAttribute('role', 'group')
    dom.setAttribute('aria-label', 'Selection formatting')
    dom.addEventListener('mousedown', (event) => event.preventDefault())
    dom.addEventListener('keydown', (event) => {
      if (event.key !== 'Escape') return
      event.preventDefault()
      event.stopPropagation()
      view.focus()
      view.dispatch({ effects: dismiss.of(null) })
    })

    for (const group of actions) {
      const cluster = doc.createElement('div')
      cluster.className = 'dn-selection-toolbar-group'
      for (const { label, icon, run } of group) {
        const button = doc.createElement('button')
        button.type = 'button'
        button.title = label
        button.setAttribute('aria-label', label)
        const ns = 'http://www.w3.org/2000/svg'
        const svg = doc.createElementNS(ns, 'svg')
        svg.setAttribute('viewBox', '0 0 24 24')
        svg.setAttribute('aria-hidden', 'true')
        const path = doc.createElementNS(ns, 'path')
        path.setAttribute('d', icon)
        svg.append(path)
        button.append(svg)
        button.addEventListener('click', () => {
          view.focus()
          run(view)
        })
        cluster.append(button)
      }
      dom.append(cluster)
    }
    return { dom }
  }

  function tooltip(state: EditorState): Tooltip | null {
    const { main, ranges } = state.selection
    if (state.readOnly || main.empty || ranges.length !== 1) return null
    return { pos: main.from, above: true, arrow: true, create }
  }

  const selectionTooltip = StateField.define<Tooltip | null>({
    create: tooltip,
    update(current, tr) {
      if (tr.effects.some((effect) => effect.is(dismiss))) return null
      return tr.docChanged || !tr.startState.selection.eq(tr.state.selection)
        ? tooltip(tr.state)
        : current
    },
    provide: (field) => showTooltip.from(field),
  })
  return [
    selectionTooltip,
    keymap.of([
      {
        key: 'Escape',
        run(view) {
          if (!view.state.field(selectionTooltip)) return false
          view.dispatch({ effects: dismiss.of(null) })
          return true
        },
      },
    ]),
  ]
}
