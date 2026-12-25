import type { SystemShortcutsStatus } from '../../types/shortcuts'
import { Get, Register } from '../../../wailsjs/go/wailsadapter/ShortcutsAPI'

type RawStatus = Awaited<ReturnType<typeof Get>>['data']

const toStatus = (
  value: RawStatus | null | undefined,
): SystemShortcutsStatus => {
  const raw = value ?? ({} as RawStatus)
  return {
    available: raw.available === true,
    message: raw.message ?? '',
    showHideCommand: raw.showHideCommand ?? '',
    quickNoteCommand: raw.quickNoteCommand ?? '',
    showHideAccel: raw.showHideAccel ?? '',
    quickNoteAccel: raw.quickNoteAccel ?? '',
  }
}

export const systemShortcutsService = {
  get: async () => toStatus((await Get())?.data),
  register: async (showHide: string, quickNote: string) =>
    toStatus((await Register({ showHide, quickNote })).data),
}
