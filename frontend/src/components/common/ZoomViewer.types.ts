export type ZoomViewerProps = {
  kind: 'image' | 'diagram'
  src?: string
  alt?: string
  source?: string
}

export type ZoomViewerEmits = { close: [] }
