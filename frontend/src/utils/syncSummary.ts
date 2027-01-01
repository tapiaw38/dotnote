import type { SyncStatus } from '../types/cloudSync'
import { uiLocale } from './noteDisplay'

export function syncSummary(status: SyncStatus) {
  switch (status.phase) {
    case 'off':
      return 'Sync is off'
    case 'syncing':
      return 'Syncing…'
    case 'paused':
      return 'Sync paused. Tap to review'
    case 'retrying':
      return 'Waiting for connection'
  }
  if (status.pending > 0) return 'Changes waiting'
  if (!status.lastSyncedAt) return 'Waiting for first sync'
  const date = new Date(status.lastSyncedAt)
  const today = date.toDateString() === new Date().toDateString()
  return `Synced ${date.toLocaleString(uiLocale, {
    ...(!today && { month: 'short', day: 'numeric' }),
    hour: 'numeric',
    minute: '2-digit',
  })}`
}
