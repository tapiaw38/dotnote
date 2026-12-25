import type { ActionMenuItem } from '../../types/menu'

export type DnActionMenuProps = {
  anchor: HTMLElement | null
  items: ActionMenuItem[]
  align?: 'start' | 'end'
}

export type DnActionMenuEmits = {
  pick: [id: string]
  close: []
}
