import type { PaneName } from '../../types/layout'

export type NoteListPaneEmits = {
  splitStart: [pane: PaneName, event: PointerEvent]
  splitReset: [pane: PaneName]
  splitKey: [pane: PaneName, event: KeyboardEvent]
}

export type NoteListPaneProps = {
  widths: { sidebar: number; list: number }
  maxima: { sidebar: number; list: number }
  limits: Record<PaneName, { min: number; max: number }>
}
