export type FilterEntry = {
  value: string
  count: number
}

export type SidebarFilterListProps = {
  id: string
  kind: 'status' | 'tag'
  entries: FilterEntry[]
  activeValue: string
  emptyText?: string
}

export type SidebarFilterListEmits = {
  select: [value: string]
}
