import { StateField, type EditorState } from '@codemirror/state'
import { EditorView, showTooltip, type Tooltip } from '@codemirror/view'
import { applyTableCommand, tableAt, type TableCommand } from './table'

const buttons: { command: TableCommand; label: string; text: string }[] = [
  { command: 'format', label: 'Format table', text: 'Format' },
  { command: 'align-left', label: 'Align left', text: 'L' },
  { command: 'align-center', label: 'Align center', text: 'C' },
  { command: 'align-right', label: 'Align right', text: 'R' },
  { command: 'add-row', label: 'Add row', text: '+Row' },
  { command: 'delete-row', label: 'Delete row', text: '-Row' },
  { command: 'add-column', label: 'Add column', text: '+Col' },
  { command: 'delete-column', label: 'Delete column', text: '-Col' },
  { command: 'move-row-up', label: 'Move row up', text: '↑' },
  { command: 'move-row-down', label: 'Move row down', text: '↓' },
  { command: 'move-column-left', label: 'Move column left', text: '←' },
  { command: 'move-column-right', label: 'Move column right', text: '→' },
]

function insideTable(state: EditorState) {
  const head = state.selection.main.head
  const line = state.doc.lineAt(head)
  if (!line.text.includes('|')) return false
  let start = line.number
  while (start > 1 && state.doc.line(start - 1).text.includes('|')) start--
  let end = line.number
  while (end < state.doc.lines && state.doc.line(end + 1).text.includes('|'))
    end++
  if (end - start < 1) return false
  const second = state.doc.line(start + 1).text
  return second
    .split('|')
    .some((cell) => /^:?-{1,}:?$/.test(cell.trim().replace(/\s+/g, '')))
}

export function tableToolbar() {
  function create(view: EditorView) {
    const dom = document.createElement('div')
    dom.className = 'dn-table-toolbar'
    dom.setAttribute('role', 'toolbar')
    dom.setAttribute('aria-label', 'Table editing')
    dom.addEventListener('mousedown', (event) => event.preventDefault())
    for (const item of buttons) {
      const button = document.createElement('button')
      button.type = 'button'
      button.textContent = item.text
      button.title = item.label
      button.setAttribute('aria-label', item.label)
      button.addEventListener('click', () => {
        applyTableCommand(view, item.command)
        view.focus()
      })
      dom.append(button)
    }
    return { dom }
  }
  function tooltip(state: EditorState): Tooltip | null {
    if (!state.selection.main.empty || !insideTable(state)) return null
    const pos = state.doc.lineAt(state.selection.main.head).from
    return { pos, above: true, create }
  }
  const field = StateField.define<Tooltip | null>({
    create: tooltip,
    update(current, tr) {
      if (tr.docChanged || !tr.startState.selection.eq(tr.state.selection)) {
        return tooltip(tr.state)
      }
      return current
    },
    provide: (f) => showTooltip.from(f),
  })
  return field
}

export function tableCursorInTable(state: EditorState) {
  return insideTable(state)
}

export function tableExistsAtCursor(view: EditorView) {
  return Boolean(tableAt(view))
}
