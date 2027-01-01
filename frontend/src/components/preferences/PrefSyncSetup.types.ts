import type { SyncSetup } from '../../types/cloudSync'

export type PrefSyncSetupProps = {
  mode: SyncSetup['mode']
  recoveryCode: string
  busy: boolean
  error: string
}

export type PrefSyncSetupEmits = {
  confirm: [lastGroup: string]
  join: [code: string]
  resume: []
  cancel: []
  copy: []
  hide: []
}
