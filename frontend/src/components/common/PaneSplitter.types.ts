import type { PaneName } from '../../types/layout'

export type PaneSplitterProps = {
  id: string
  pane: PaneName
  label: string
  min: number
  max: number
  now: number
}

export type PaneSplitterEmits = {
  start: [pane: PaneName, event: PointerEvent]
  reset: [pane: PaneName]
  key: [pane: PaneName, event: KeyboardEvent]
}
