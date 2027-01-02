import { defineStore } from 'pinia'
import { ref } from 'vue'
import type { CloudSyncService } from '../services/cloudSync/cloudSyncService'
import type { SyncStatus, UnusedImageRef } from '../types/cloudSync'

export const useCloudSyncStore = (service: CloudSyncService) =>
  defineStore('cloudSync', () => {
    const status = ref<SyncStatus>({
      compressImages: true,
      phase: 'off',
      reason: '',
      lastSyncedAt: null,
      pending: 0,
      conflicts: 0,
      skipped: 0,
    })
    const busy = ref(false)
    const available = ref(false)
    let statusVersion = 0

    async function refresh() {
      const version = statusVersion
      available.value = false
      const result = await service.status()
      if (version === statusVersion) status.value = result
      available.value = true
    }

    async function run<T>(task: () => Promise<T>): Promise<T> {
      if (busy.value) throw new Error('Sync is busy.')
      busy.value = true
      try {
        return await task()
      } finally {
        busy.value = false
      }
    }

    function apply(next: SyncStatus) {
      statusVersion += 1
      status.value = next
      available.value = true
    }

    return {
      status,
      busy,
      available,
      refresh,
      apply,
      start: () => run(service.start),
      confirm: (group: string) => run(() => service.confirm(group)),
      join: (code: string) => run(() => service.join(code)),
      resume: () => run(service.resume),
      cancel: () => service.cancel(),
      syncNow: () => run(service.syncNow),
      setImageCompression: (enabled: boolean) =>
        run(async () => {
          await service.setImageCompression(enabled)
          status.value = { ...status.value, compressImages: enabled }
        }),
      listUnusedImages: () => run(service.listUnusedImages),
      deleteUnusedImages: (items: UnusedImageRef[]) =>
        run(() => service.deleteUnusedImages(items)),
      recoveryCode: () => run(service.recoveryCode),
      disable: () => run(service.disable),
      deleteCloudCopy: () => run(service.deleteCloudCopy),
    }
  })
