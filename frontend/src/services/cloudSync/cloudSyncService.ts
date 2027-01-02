import { EventsOn } from '../../../wailsjs/runtime/runtime'
import type {
  DeleteUnusedResult,
  SyncSetup,
  SyncStatus,
  UnusedImageRef,
  UnusedImages,
} from '../../types/cloudSync'

type SyncBridge = {
  GetSyncStatus: () => Promise<{ data: SyncStatus }>
  SetSyncImageCompression: (enabled: boolean) => Promise<unknown>
  ListUnusedImages: () => Promise<{ data: UnusedImages }>
  DeleteUnusedImages: (
    items: UnusedImageRef[],
  ) => Promise<{ data: DeleteUnusedResult }>
  StartSyncSetup: () => Promise<{ data: SyncSetup }>
  ConfirmSyncSetup: (request: { lastGroup: string }) => Promise<unknown>
  JoinSync: (request: { code: string }) => Promise<unknown>
  ResumeSync: () => Promise<unknown>
  CancelSyncSetup: () => Promise<unknown>
  SyncNow: () => Promise<unknown>
  ShowSyncRecoveryCode: () => Promise<{ data: { recoveryCode: string } }>
  DisableSync: () => Promise<unknown>
  DeleteCloudCopy: () => Promise<unknown>
}

function bridge(): SyncBridge {
  const root = window as unknown as {
    go?: { wailsadapter?: { CloudSyncAPI?: SyncBridge } }
  }
  const api = root.go?.wailsadapter?.CloudSyncAPI
  if (!api) throw new Error('Cloud sync is not available yet.')
  return api
}

export const cloudSyncService = {
  status: async () => {
    const { data } = await bridge().GetSyncStatus()
    if (!data) throw new Error('Cloud sync is not available yet.')
    return { ...data, compressImages: data.compressImages ?? true }
  },
  setImageCompression: (enabled: boolean) =>
    bridge().SetSyncImageCompression(enabled),
  listUnusedImages: async () => {
    const { data } = await bridge().ListUnusedImages()
    return { ...data, items: data.items ?? [] }
  },
  deleteUnusedImages: async (items: UnusedImageRef[]) =>
    (await bridge().DeleteUnusedImages(items)).data,
  start: async () => (await bridge().StartSyncSetup()).data,
  confirm: (lastGroup: string) => bridge().ConfirmSyncSetup({ lastGroup }),
  join: (code: string) => bridge().JoinSync({ code }),
  resume: () => bridge().ResumeSync(),
  cancel: () => bridge().CancelSyncSetup(),
  syncNow: () => bridge().SyncNow(),
  recoveryCode: async () =>
    (await bridge().ShowSyncRecoveryCode()).data.recoveryCode,
  disable: () => bridge().DisableSync(),
  deleteCloudCopy: () => bridge().DeleteCloudCopy(),
  onStatus: (callback: (status: SyncStatus) => void) =>
    EventsOn('sync:status', (status: SyncStatus) =>
      callback({ ...status, compressImages: status.compressImages ?? true }),
    ),
}

export type CloudSyncService = typeof cloudSyncService
