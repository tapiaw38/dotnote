import type { SyncPauseHelp, SyncStatus } from '../../types/cloudSync'

export type PrefSyncStatusProps = { status: SyncStatus; busy: boolean }
export type PrefSyncStatusEmits = {
  action: [action: SyncPauseHelp['action']]
  retry: []
}
