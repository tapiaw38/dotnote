export type ExternalNoteLinkEvent = {
  link: string
  sequence: number
}

export type NoteLinkTarget = {
  id: string
  anchor: string
  lines?: { from: number; to: number }
}
