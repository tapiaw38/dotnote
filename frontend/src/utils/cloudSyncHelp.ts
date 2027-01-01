import type { SyncPauseHelp, SyncReason } from '../types/cloudSync'

const help: Record<SyncReason, SyncPauseHelp> = {
  '': { message: 'Sync is paused.', action: 'retry', label: 'Try again' },
  session: {
    message: 'Sign in to continue syncing.',
    action: 'profile',
    label: 'Open Profile',
  },
  plan: {
    message: 'Your plan does not include Cloud Sync.',
    action: 'profile',
    label: 'Open Profile',
  },
  free_ended: {
    message: 'Your Cloud Sync trial has ended.',
    action: 'profile',
    label: 'Open Profile',
  },
  quota: {
    message: 'Cloud storage is full. Free space or change your plan.',
    action: 'profile',
    label: 'Open Profile',
  },
  key: {
    message: 'The recovery key is unavailable or incorrect.',
    action: 'recovery',
    label: 'Enter recovery code',
  },
  format: {
    message: 'This library needs a newer version of Dotnote.',
    action: 'update',
    label: 'Update Dotnote',
  },
  library_missing: {
    message:
      'The cloud copy is missing. Turn off Sync and turn it on again. Notes on this device stay here.',
    action: 'disable',
    label: 'Turn off',
  },
  library_changed: {
    message:
      'The cloud library changed. Turn off Sync and turn it on again. Notes on this device stay here.',
    action: 'disable',
    label: 'Turn off',
  },
  account_changed: {
    message: 'This library belongs to a different account.',
    action: 'profile',
    label: 'Open Profile',
  },
  keyring: {
    message: 'The system keyring is unavailable. Unlock it and try again.',
    action: 'retry',
    label: 'Try again',
  },
  content: {
    message:
      'Some cloud content could not be read. Update Dotnote or contact support.',
    action: 'none',
    label: 'Contact support',
  },
  unknown: {
    message: 'Sync could not continue. Try again or contact support.',
    action: 'retry',
    label: 'Try again',
  },
}

export function syncPauseHelp(reason: SyncReason): SyncPauseHelp {
  return help[reason] ?? help.unknown
}
