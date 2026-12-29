import type { CaptureContext } from './context'

export const prefsNotesCapture = {
  names: ['prefs-notes'],
  run: async ({ modal }: CaptureContext) => {
    return modal.open({ kind: 'preferences', tab: 'notes' })
  },
}
