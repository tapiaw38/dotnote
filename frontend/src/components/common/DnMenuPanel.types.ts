import type { ActionMenuItem } from '../../types/menu'

export type DnMenuPanelProps = {
  items: ActionMenuItem[]
  depth: number
  path: number[]
  openDepth: number
}

export type DnMenuPanelEmits = {
  hover: [depth: number, index: number]
  activate: [depth: number, index: number]
}
