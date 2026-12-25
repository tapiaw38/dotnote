import type { DnMenuItem } from './DnMenu.types'

export type DnDropdownProps = {
  label: string
  value: string
  items: DnMenuItem[]
  displayLabel: string
  searchPlaceholder?: string
  emptyLabel?: string
  bold?: boolean
  variant?: 'menu' | 'field'
}

export type DnDropdownEmits = {
  change: [value: string]
}
