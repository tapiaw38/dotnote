import { syntaxTree } from '@codemirror/language'
import { RangeSetBuilder } from '@codemirror/state'
import {
  Decoration,
  EditorView,
  ViewPlugin,
  type DecorationSet,
  type ViewUpdate,
} from '@codemirror/view'
import type { EditorPreferences } from './editor.types'

export type WrapMode = 'off' | 'all' | 'prose' | 'unwrap-at-cursor'

const nowrap = Decoration.line({ class: 'dn-nowrap' })
const blockNames = new Set(['Table', 'FencedCode', 'CodeBlock'])

function unwrapDecorations(view: EditorView, mode: WrapMode): DecorationSet {
  if (mode === 'off' || mode === 'all') return Decoration.none
  const builder = new RangeSetBuilder<Decoration>()
  const doc = view.state.doc
  const addBlock = (from: number, to: number) => {
    const first = doc.lineAt(Math.max(0, from)).number
    const last = doc.lineAt(Math.max(0, Math.min(doc.length, to - 1))).number
    for (let n = first; n <= last; n++) {
      const line = doc.line(n)
      builder.add(line.from, line.from, nowrap)
    }
  }
  if (mode === 'prose') {
    for (const { from, to } of view.visibleRanges) {
      syntaxTree(view.state).iterate({
        from,
        to,
        enter(node) {
          if (blockNames.has(node.name)) {
            addBlock(node.from, Math.max(node.from + 1, node.to))
            return false
          }
        },
      })
    }
    return builder.finish()
  }
  const head = view.state.selection.main.head
  let node: ReturnType<ReturnType<typeof syntaxTree>['resolveInner']> | null =
    syntaxTree(view.state).resolveInner(head, 1)
  while (node && !blockNames.has(node.name)) node = node.parent
  if (node) addBlock(node.from, Math.max(node.from + 1, node.to))
  return builder.finish()
}

export function wrappingExtensions(preferences: EditorPreferences) {
  const mode: WrapMode =
    preferences.wrapMode ?? (preferences.wrap ? 'all' : 'off')
  if (mode === 'off') return []
  if (mode === 'all') return [EditorView.lineWrapping]
  const plugin = ViewPlugin.fromClass(
    class {
      decorations: DecorationSet
      constructor(view: EditorView) {
        this.decorations = unwrapDecorations(view, mode)
      }
      update(update: ViewUpdate) {
        if (
          update.docChanged ||
          update.viewportChanged ||
          update.selectionSet ||
          update.transactions.length
        ) {
          this.decorations = unwrapDecorations(update.view, mode)
        }
      }
    },
    { decorations: (plugin) => plugin.decorations },
  )
  return [EditorView.lineWrapping, plugin]
}
