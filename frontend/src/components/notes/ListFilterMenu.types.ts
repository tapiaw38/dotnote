export type ListFilterMenuProps = {
  anchor: HTMLElement | null
  status: string
  tag: string
  statuses: readonly string[]
  tags: string[]
}

export type ListFilterMenuEmits = {
  change: [status: string, tag: string]
  close: []
}
