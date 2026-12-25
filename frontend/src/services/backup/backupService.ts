import type { AutomaticBackup } from '../../types/backup'
import {
  Choose,
  CreateBackup,
  Disable,
  Get,
  Now,
  RestoreBackup,
} from '../../../wailsjs/go/wailsadapter/BackupAPI'
import { EventsOn } from '../../../wailsjs/runtime/runtime'

type RawStatus = Awaited<ReturnType<typeof Get>>['data']

const toStatus = (value: RawStatus | null | undefined): AutomaticBackup => {
  const raw = value ?? ({} as RawStatus)
  return {
    enabled: raw.enabled,
    working: raw.working,
    paused: raw.paused,
    problem: raw.problem ?? '',
    folder: raw.folder ?? '',
    file: raw.file ?? '',
    lastSaved: raw.lastSaved ?? null,
  }
}

export const backupService = {
  create: (path: string, replace = false) => CreateBackup({ path, replace }),
  restore: async (path: string) => (await RestoreBackup({ path })).data,
  automatic: async () => toStatus((await Get())?.data),
  chooseFolder: async () => toStatus((await Choose()).data),
  disable: async () => toStatus((await Disable()).data),
  now: async () => toStatus((await Now()).data),
  onState: (callback: (status: AutomaticBackup) => void) =>
    EventsOn('backup:state', (raw: RawStatus) => callback(toStatus(raw))),
}
