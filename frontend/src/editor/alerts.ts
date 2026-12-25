import { RangeSetBuilder } from '@codemirror/state'
import {
  Decoration,
  ViewPlugin,
  type DecorationSet,
  type EditorView,
  type ViewUpdate,
} from '@codemirror/view'

const alertStart = /^>\s*\[!(NOTE|TIP|IMPORTANT|WARNING|CAUTION)\]/i
const alertLine = (type: string) =>
  Decoration.line({ class: `dn-alert dn-alert-${type.toLowerCase()}` })

function buildAlerts(view: EditorView): DecorationSet {
  const builder = new RangeSetBuilder<Decoration>()
  const doc = view.state.doc
  let current = ''
  for (let number = 1; number <= doc.lines; number++) {
    const line = doc.line(number)
    const match = alertStart.exec(line.text)
    if (match) {
      current = match[1].toUpperCase()
    } else if (!line.text.startsWith('>')) {
      current = ''
    }
    if (current) {
      builder.add(line.from, line.from, alertLine(current))
    }
  }
  return builder.finish()
}

export const mdAlerts = ViewPlugin.fromClass(
  class {
    decorations: DecorationSet
    constructor(view: EditorView) {
      this.decorations = buildAlerts(view)
    }
    update(update: ViewUpdate) {
      if (update.docChanged || update.viewportChanged) {
        this.decorations = buildAlerts(update.view)
      }
    }
  },
  { decorations: (plugin) => plugin.decorations },
)
