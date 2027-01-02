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
  compressImages: boolean
  phase: SyncPhase
  reason: SyncReason
  lastSyncedAt: number | null
  pending: number
  conflicts: number
  skipped: number
}

export type UnusedImage = {
  entityId: string
  revision: number
  sizeBytes: number
  since: number
  attachmentId: string
  noteTitle: string
}

export type UnusedImages = {
  count: number
  bytes: number
  items: UnusedImage[]
}
export type UnusedImageRef = { entityId: string; revision: number }
export type DeleteUnusedResult = {
  deleted: number
  skipped: number
  freedBytes: number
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
