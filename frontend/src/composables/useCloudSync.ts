import { storeToRefs } from 'pinia'
import { cloudSyncService } from '../services/cloudSync/cloudSyncService'
import { clipboardService } from '../services/clipboard/clipboardService'
import { useCloudSyncStore } from '../stores/cloudSyncStore'
import { useModalStore } from '../stores/modalStore'

export function useCloudSync() {
  const store = useCloudSyncStore(cloudSyncService)()
  const modal = useModalStore()
  const { status, busy, available } = storeToRefs(store)

  return {
    status,
    busy,
    available,
    refresh: store.refresh,
    apply: store.apply,
    listen: cloudSyncService.onStatus,
    start: store.start,
    confirm: store.confirm,
    join: store.join,
    resume: store.resume,
    cancel: store.cancel,
    syncNow: store.syncNow,
    setImageCompression: store.setImageCompression,
    listUnusedImages: store.listUnusedImages,
    deleteUnusedImages: store.deleteUnusedImages,
    recoveryCode: store.recoveryCode,
    disable: store.disable,
    deleteCloudCopy: store.deleteCloudCopy,
    copy: clipboardService.write,
    openPreferences: () => modal.open({ kind: 'preferences', tab: 'sync' }),
    openProfile: () => modal.open({ kind: 'preferences', tab: 'profile' }),
  }
}
