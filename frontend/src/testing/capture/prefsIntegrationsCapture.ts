import type { CaptureContext } from './context'

export const prefsIntegrationsCapture = {
  names: ['prefs-integrations'],
  run: async ({ modal }: CaptureContext) => {
    return modal.open({ kind: 'preferences', tab: 'integrations' })
  },
}
