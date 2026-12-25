export type PlatformProbeProps = {
  droppedPaths: string[]
  pastedImage: string
}

export type PlatformProbeEmits = {
  paste: [event: ClipboardEvent]
}
