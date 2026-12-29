import type { QuickEntry } from '../../types/library'

export type PaletteEntry = QuickEntry & {
  group: string
  detail?: string
  icon?: string
  count?: number
  path?: string
  secondary?: () => boolean
  alternative?: () => void
  altHint?: string
}
