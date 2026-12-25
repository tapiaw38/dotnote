import { syntaxTree } from '@codemirror/language'
import { EditorSelection } from '@codemirror/state'
import type { EditorView } from '@codemirror/view'
import type { FormatKind } from './editor.types'

const markers: Record<FormatKind, string> = {
  bold: '**',
  italic: '*',
  code: '`',
  strikethrough: '~~',
}

const inlineNodes: Record<FormatKind, string> = {
  bold: 'StrongEmphasis',
  italic: 'Emphasis',
  code: 'InlineCode',
  strikethrough: 'Strikethrough',
}

export function format(view: EditorView, kind: FormatKind) {
  const marker = markers[kind]
  if (typeof marker !== 'string') return false
  const { state } = view
  view.dispatch(
    state.changeByRange((range) => {
      const select = (from: number, to: number) =>
        range.anchor <= range.head
          ? EditorSelection.range(from, to)
          : EditorSelection.range(to, from)
      if (!range.empty) {
        for (let node = syntaxTree(state).resolveInner(range.from, 1); ;) {
          if (node.name === inlineNodes[kind]) {
            const open = node.firstChild
            const close = node.lastChild
            if (open && close && open.to <= close.from) {
              const whole = range.from === node.from && range.to === node.to
              const body = range.from === open.to && range.to === close.from
              if (whole || body) {
                let text = state.sliceDoc(open.to, close.from)
                if (
                  kind === 'code' &&
                  /^ .* $/s.test(text) &&
                  /\S/.test(text)
                ) {
                  text = text.slice(1, -1)
                }
                return {
                  changes: { from: node.from, to: node.to, insert: text },
                  range: select(node.from, node.from + text.length),
                }
              }
            }
          }
          if (!node.parent) break
          node = node.parent
        }
      }
      const selected = state.sliceDoc(range.from, range.to)
      let backticks = 0
      if (kind === 'code') {
        for (const match of selected.matchAll(/`+/g)) {
          backticks = Math.max(backticks, match[0].length)
        }
      }
      const padded =
        backticks > 0 ||
        (kind === 'code' && /^ .* $/s.test(selected) && /\S/.test(selected))
      const fence = backticks ? '`'.repeat(backticks + 1) : marker
      const delimiter = padded ? fence + ' ' : fence
      const closing = padded ? ' ' + fence : fence
      const after = range.from + delimiter.length
      return {
        changes: {
          from: range.from,
          to: range.to,
          insert: delimiter + selected + closing,
        },
        range: select(after, after + selected.length),
      }
    }),
    { userEvent: 'input.format' },
  )
  return true
}
