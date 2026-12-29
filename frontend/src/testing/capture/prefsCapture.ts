import type { CaptureContext } from './context'

export const prefsCapture = {
  names: ['prefs'],
  run: async ({ modal }: CaptureContext) => {
    return modal.open({ kind: 'preferences' })
  },
}
