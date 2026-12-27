export type DnMenuItem = {
  value: string
  label: string
  selected?: boolean
  status?: string
  check?: boolean
  path?: string
  icon?: string
  level?: number
}

export type DnMenuProps = {
  anchor: HTMLElement | null
  items: DnMenuItem[]
  heading?: string
  searchPlaceholder?: string
  emptyLabel?: string
  alignRight?: boolean
  variant?: 'menu' | 'field'
}

export type DnMenuEmits = {
  pick: [value: string]
  close: []
}

export type Row = { item: DnMenuItem; matched: number[] }
