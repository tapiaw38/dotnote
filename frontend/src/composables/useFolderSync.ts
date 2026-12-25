import { storeToRefs } from 'pinia'
import { folderSyncService } from '../services/folderSync/folderSyncService'
import { useFolderSyncStore } from '../stores/folderSyncStore'
import { useUiStore } from '../stores/uiStore'
import { useNoteSave } from './useNoteSave'
import { useNotices } from './useNotices'

export function useFolderSync() {
  const store = useFolderSyncStore(folderSyncService)()
  const { flushSave } = useNoteSave()
  const { fail } = useNotices()
  const ui = useUiStore()
  const refs = storeToRefs(store)

  const refresh = () => store.refresh().catch(() => undefined)

  async function act(task: () => Promise<void>, done: string) {
    try {
      await task()
      ui.notify(done)
    } catch (error) {
      fail(error)
      await refresh()
    }
  }

  async function relink(notebookId: string, folder: string) {
    try {
      const result = await store.relink(notebookId, folder)
      if (result.conflicts)
        ui.warn(
          `Folder link moved. ${result.conflicts} conflict(s): both versions were kept.`,
        )
      else ui.notify('Folder link moved.')
    } catch (error) {
      fail(error)
    }
    await refresh()
  }

  return {
    ...refs,
    binding: store.binding,
    missingFiles: store.missingFiles,
    apply: store.apply,
    dismiss: store.dismiss,
    refresh,
    relink,
    status: folderSyncService.status,
    checkRelink: folderSyncService.checkRelink,
    suggest: folderSyncService.suggest,
    enable: async (folder: string, notebookId: string, only: string[] = []) => {
      store.apply(await folderSyncService.enable(folder, notebookId, only))
    },
    recreateFile: (notebookId: string, noteId: string) =>
      act(async () => {
        await flushSave()
        await store.recreateFile(notebookId, noteId)
      }, 'File recreated.'),
    skipNote: (notebookId: string, noteId: string) =>
      act(
        () => store.skipNote(notebookId, noteId),
        'This note is no longer synchronized.',
      ),
    disable: (notebookId: string) =>
      act(() => store.disable(notebookId), 'Folder sync is off.'),
  }
}
