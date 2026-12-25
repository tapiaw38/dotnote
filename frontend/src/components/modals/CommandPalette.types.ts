import type { QuickEntry } from '../../types/library'

export type PaletteEntry = QuickEntry & {
  group: string
  detail?: string
  alternative?: () => void
  altHint?: string
}
