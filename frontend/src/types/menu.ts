import type {
  BlockKind,
  EditorCommand,
  FormatKind,
} from '../editor/editor.types'
import type { CapturedRange } from '../editor/editor.types'
export type ActionMenuItem =
  | { type: 'separator' }
  | {
      id?: string
      label: string
      shortcut?: string
      disabled?: boolean
      items?: ActionMenuItem[]
      type?: 'item'
    }

export type ActionMenuEntry = Exclude<ActionMenuItem, { type: 'separator' }>

export function isSeparator(
  item: ActionMenuItem,
): item is { type: 'separator' } {
  return item.type === 'separator'
}

export type EditorBridge = {
  undo: () => void
  redo: () => void
  command: (name: EditorCommand) => void
  format: (kind: FormatKind) => void
  block: (kind: BlockKind) => void
  focus: () => void
  goToLine: (line: number) => void
  selectLines: (from: number, to: number) => void
  insert: (text: string) => void
  insertBlock: (text: string) => void
  typeText: (text: string) => void
  reload: (id: string, body: string) => void
  captureRange: () => CapturedRange | null
  applyRange: (target: CapturedRange | null, text: string) => boolean
}
