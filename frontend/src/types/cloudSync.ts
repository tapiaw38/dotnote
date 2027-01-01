export type SyncPhase = 'off' | 'syncing' | 'idle' | 'retrying' | 'paused'

export type SyncReason =
  | ''
  | 'session'
  | 'plan'
  | 'free_ended'
  | 'quota'
  | 'key'
  | 'format'
  | 'library_missing'
  | 'library_changed'
  | 'account_changed'
  | 'keyring'
  | 'content'
  | 'unknown'

export type SyncStatus = {
  phase: SyncPhase
  reason: SyncReason
  lastSyncedAt: number | null
  pending: number
  conflicts: number
  skipped: number
}

export type SyncSetup = {
  mode: 'new' | 'join' | 'resume'
  recoveryCode?: string
}

export type SyncPauseHelp = {
  message: string
  action: 'profile' | 'retry' | 'recovery' | 'update' | 'none' | 'disable'
  label: string
}
