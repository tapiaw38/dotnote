import type { MarkdownEditor } from '../../editor/editor.types'
import { registerEditorBridge } from '../useCommands'

export function useEditorBridge(created: MarkdownEditor) {
  registerEditorBridge({
    undo: () => created.undo(),
    redo: () => created.redo(),
    command: (name) => created.command(name),
    format: (kind) => created.format(kind),
    block: (kind) => created.block(kind),
    focus: () => created.focus(),
    goToLine: (line) => created.goToLine(line),
    selectLines: (from, to) => created.selectLines(from, to),
    insert: (text) => created.insert(text),
    insertBlock: (text) => created.insertBlock(text),
    typeText: (text) => created.typeText(text),
    reload: (id, body) => created.setNote(id, body, true),
    captureRange: () => created.captureRange(),
    applyRange: (target, text) => created.applyRange(target, text),
  })
}
