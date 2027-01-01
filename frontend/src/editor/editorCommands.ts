import { isolateHistory, redo, undo } from '@codemirror/commands'
import { EditorView } from '@codemirror/view'
import type {
  CapturedRange,
  EditorSession,
  FormatKind,
  MarkdownEditor,
} from './editor.types'
import { applyBlock } from './blockFormat'
import { format } from './format'
import { createCommandRunner } from './nativeCommands'

export function createEditorCommands(
  view: EditorView,
  session: EditorSession,
): Pick<
  MarkdownEditor,
  | 'focus'
  | 'getBody'
  | 'goToLine'
  | 'selectLines'
  | 'insert'
  | 'typeText'
  | 'insertBlock'
  | 'format'
  | 'block'
  | 'undo'
  | 'redo'
  | 'command'
  | 'captureRange'
  | 'applyRange'
> {
  return {
    focus() {
      view.focus()
    },
    getBody() {
      return view.state.doc.toString()
    },
    goToLine(number) {
      const line = view.state.doc.line(
        Math.max(1, Math.min(number, view.state.doc.lines)),
      )
      view.dispatch({
        selection: { anchor: line.from },
        effects: EditorView.scrollIntoView(line.from, { y: 'center' }),
      })
      view.focus()
    },
    selectLines(from, to) {
      const lines = view.state.doc.lines
      const start = Math.max(1, Math.min(from, lines))
      const end = Math.max(start, Math.min(to, lines))
      const first = view.state.doc.line(start)
      const last = view.state.doc.line(end)
      view.dispatch({
        selection: { anchor: first.from, head: last.to },
        effects: EditorView.scrollIntoView(first.from, { y: 'center' }),
      })
      view.focus()
    },
    insert(text) {
      if (session.activeId === null) return
      view.dispatch(view.state.replaceSelection(text), { userEvent: 'input' })
      view.focus()
    },
    typeText(text) {
      if (session.activeId === null) return
      view.focus()
      view.dispatch({
        ...view.state.replaceSelection(text),
        userEvent: 'input.type',
      })
    },
    insertBlock(text) {
      if (session.activeId === null) return
      const doc = view.state.doc
      const at = doc.lineAt(view.state.selection.main.to).to
      const before = at && doc.sliceString(at - 1, at) !== '\n' ? '\n\n' : ''
      const after =
        at === doc.length || doc.sliceString(at, at + 1) !== '\n' ? '\n' : ''
      const insert = before + text + after
      view.dispatch({
        changes: { from: at, insert },
        selection: { anchor: at + insert.length },
        annotations: isolateHistory.of('full'),
        scrollIntoView: true,
        userEvent: 'input',
      })
      view.focus()
    },
    format(kind: FormatKind) {
      if (session.activeId !== null && format(view, kind)) view.focus()
    },
    block(kind) {
      if (session.activeId === null) return
      applyBlock(view, kind)
      view.focus()
    },
    undo() {
      undo(view)
      view.focus()
    },
    redo() {
      redo(view)
      view.focus()
    },
    command: createCommandRunner(view),
    captureRange(): CapturedRange | null {
      if (session.activeId === null || view.state.selection.ranges.length !== 1)
        return null
      const { from, to } = view.state.selection.main
      const doc = view.state.doc
      return {
        id: session.activeId,
        doc,
        from,
        to,
        text: doc.sliceString(from, to),
      }
    },
    applyRange(target, text) {
      if (
        !target ||
        target.id !== session.activeId ||
        view.state.doc !== target.doc
      )
        return false
      view.dispatch({
        changes: { from: target.from, to: target.to, insert: text },
        selection: { anchor: target.from + text.length },
        annotations: isolateHistory.of('full'),
        scrollIntoView: true,
        userEvent: 'input',
      })
      view.focus()
      return true
    },
  }
}
