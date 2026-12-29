import { Compartment, EditorState } from '@codemirror/state'
import {
  EditorView,
  highlightActiveLine,
  highlightActiveLineGutter,
  lineNumbers,
} from '@codemirror/view'
import { copyMenu } from './copyLink'
import { selectedLines } from './lineLinks'

type Vim = { enabled: () => boolean; relative: () => boolean }

export function createGutterController(
  vim: Vim,
  lineLink: (from: number, to: number) => string,
) {
  const gutter = new Compartment()
  const lineStyle = new Compartment()
  let lines = false
  let activeLine = false
  let cursorScrollMargin = 0

  const scrollCaret = (view: () => EditorView) =>
    EditorState.transactionExtender.of((tr) => {
      if (!cursorScrollMargin || !tr.scrollIntoView || tr.effects.length)
        return null
      const yMargin = Math.min(
        cursorScrollMargin,
        view().scrollDOM.clientHeight / 3,
      )
      return yMargin > 0
        ? {
            effects: EditorView.scrollIntoView(tr.newSelection.main.head, {
              yMargin,
            }),
          }
        : null
    })

  const formatNumber = (lineNo: number, state: EditorState) => {
    if (vim.enabled() && vim.relative()) {
      const current = state.doc.lineAt(state.selection.main.head).number
      return String(Math.abs(lineNo - current))
    }
    return String(lineNo)
  }

  const extensions = () => {
    if (!lines) return []
    return [
      lineNumbers({
        formatNumber,
        domEventHandlers: {
          contextmenu(gutterView, block, event) {
            event.preventDefault()
            const { doc, selection } = gutterView.state
            const clicked = doc.lineAt(block.from).number
            const [from, to] = selection.main.empty
              ? [clicked, clicked]
              : selectedLines(gutterView.state)
            const range = [
              Math.min(from, clicked),
              Math.max(to, clicked),
            ] as const
            const mouse = event as MouseEvent
            copyMenu(
              mouse.clientX,
              mouse.clientY,
              range[0] === range[1]
                ? `Copy link to line ${range[0]}`
                : `Copy link to lines ${range[0]}–${range[1]}`,
              lineLink(...range),
            )
            return true
          },
        },
      }),
      ...(activeLine ? [highlightActiveLineGutter()] : []),
    ]
  }

  const lineHighlight = () => (activeLine ? highlightActiveLine() : [])

  return {
    scrollCaret,
    extension: () => gutter.of(extensions()),
    lineStyleExtension: () => lineStyle.of(lineHighlight()),
    activeLine: () => activeLine,
    cursorScrollMargin: () => cursorScrollMargin,
    setActiveLine(next: boolean) {
      activeLine = next
    },
    setCursorScrollMargin(next: number) {
      cursorScrollMargin = next
    },
    setLineNumbers(view: EditorView, enabled: boolean) {
      if (lines === enabled) return
      lines = enabled
      view.dispatch({ effects: gutter.reconfigure(extensions()) })
    },
    reconfigure: () => gutter.reconfigure(extensions()),
    reconfigureLineStyle: () => lineStyle.reconfigure(lineHighlight()),
  }
}
