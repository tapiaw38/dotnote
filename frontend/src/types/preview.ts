export type PreviewFind = {
  search: (query: string) => number
  next: (direction?: 1 | -1) => number
  current: () => number
  clear: () => void
  usesHighlight: () => boolean
}

export type CopyCode = (text: string) => Promise<boolean>
