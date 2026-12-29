import type { CaptureContext } from './context'

export const prefsBackupCapture = {
  names: ['prefs-backup'],
  run: async ({ modal }: CaptureContext) => {
    return modal.open({ kind: 'preferences', tab: 'backup' })
  },
}
