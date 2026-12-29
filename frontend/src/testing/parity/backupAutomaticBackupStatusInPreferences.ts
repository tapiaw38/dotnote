import { text, until } from './dom'
import type { ParityContext } from './context'

export const backupAutomaticBackupStatusInPreferences = {
  name: 'backup: automatic backup status in Preferences',
  run: async ({ modal }: ParityContext) => {
    modal.open({ kind: 'preferences', tab: 'backup' })
    return until(() =>
      text('#settingsDialog').includes('Automatic backup is off.'),
    )
  },
}
