import type {
  FolderBinding,
  RelinkPreview,
  FolderCandidate,
} from '../../types/folderSync'
import {
  CheckRelink,
  Disable,
  Enable,
  RecreateFile,
  Relink,
  SkipNote,
  Status,
  Suggest,
  SyncNow,
} from '../../../wailsjs/go/wailsadapter/FolderSyncAPI'

import { EventsOn } from '../../../wailsjs/runtime/runtime'

type RawBinding = Awaited<ReturnType<typeof Status>>['data'][number]

const toBinding = (raw: RawBinding): FolderBinding => ({
  notebookId: raw.notebookId,
  folder: raw.folder,
  conflicts: raw.conflicts ?? 0,
  lastError: raw.lastError ?? '',
  only: raw.only ?? [],
  state: (raw.state || 'active') as FolderBinding['state'],
  branch: raw.branch ?? '',
  missing: Object.entries(raw.files ?? {})
    .filter(([, file]) => file.missing)
    .map(([path, file]) => ({ noteId: file.noteId, path })),
})

const toBindings = (result: { data?: RawBinding[] } | null) =>
  (result?.data ?? []).map(toBinding)

export const folderSyncService = {
  status: async () => toBindings(await Status()),
  enable: async (folder: string, notebookId: string, only: string[] = []) =>
    toBindings(await Enable({ folder, notebookId, only })),
  disable: async (notebookId: string) =>
    toBindings(await Disable({ notebookId })),
  recreateFile: async (notebookId: string, noteId: string) =>
    toBindings(await RecreateFile({ notebookId, noteId })),
  skipNote: async (notebookId: string, noteId: string) =>
    toBindings(await SkipNote({ notebookId, noteId })),
  syncNow: () => SyncNow(),
  checkRelink: async (
    notebookId: string,
    folder: string,
  ): Promise<RelinkPreview> => (await CheckRelink({ notebookId, folder })).data,
  relink: async (notebookId: string, folder: string) =>
    (await Relink({ notebookId, folder })).data,
  suggest: async (notebookId: string): Promise<FolderCandidate[]> =>
    (await Suggest({ notebookId })).data ?? [],
  onState: (callback: () => void) => EventsOn('folder-sync:state', callback),
  onImport: (callback: () => void) => EventsOn('folder-sync:import', callback),
}

export type FolderSyncService = typeof folderSyncService
