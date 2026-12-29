import type { CaptureContext } from './context'

export const prefsEditingCapture = {
  names: ['prefs-editing'],
  run: async ({ modal }: CaptureContext) => {
    return modal.open({ kind: 'preferences', tab: 'editor' })
  },
}
