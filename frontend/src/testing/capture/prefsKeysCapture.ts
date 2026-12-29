import type { CaptureContext } from './context'

export const prefsKeysCapture = {
  names: ['prefs-keys'],
  run: async ({ modal }: CaptureContext) => {
    return modal.open({ kind: 'preferences', tab: 'keyboard' })
  },
}
