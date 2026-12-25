import { onBeforeUnmount, ref } from 'vue'
import { backupService } from '../services/backup/backupService'
import { dialogService } from '../services/dialogs/dialogService'
import type { AutomaticBackup } from '../types/backup'

export function useBackup() {
  const status = ref<AutomaticBackup | null>(null)
  let stop: (() => void) | undefined

  function watchStatus() {
    stop = backupService.onState((value) => (status.value = value))
  }

  onBeforeUnmount(() => stop?.())

  const keep = async (task: () => Promise<AutomaticBackup>) => {
    status.value = await task()
  }

  return {
    status,
    watchStatus,
    load: () => keep(backupService.automatic),
    chooseFolder: () => keep(backupService.chooseFolder),
    disable: () => keep(backupService.disable),
    backupNow: () => keep(backupService.now),
    create: (path: string) => backupService.create(path, true),
    restore: (path: string) => backupService.restore(path),
    pickBackupFile: () => dialogService.backupFile(),
    pickBackupDestination: () =>
      dialogService.saveBackup('dotnote-backup.sqlite'),
  }
}
