import { storeToRefs } from 'pinia'
import { codeLinksService } from '../services/codeLinks/codeLinksService'
import { dialogService } from '../services/dialogs/dialogService'
import { useCodeLinksStore } from '../stores/codeLinksStore'
import type { CodeEditorSettings } from '../types/codeLinks'
import { useNotices } from './useNotices'

export function useCodeLinks() {
  const store = useCodeLinksStore(codeLinksService)()
  const { attempt } = useNotices()
  const { options, folders } = storeToRefs(store)

  return {
    options,
    folders,
    loadEditor: () => attempt(store.loadEditor),
    setEditor: (settings: CodeEditorSettings) =>
      attempt(() => store.setEditor(settings)),
    getFolder: (notebookId: string) =>
      attempt(() => store.getFolder(notebookId)),
    clearFolder: (notebookId: string) =>
      attempt(() => store.setFolder(notebookId, '')),
    chooseFolder: (notebookId: string) =>
      attempt(async () => {
        const folder = await dialogService.folder()
        return folder ? store.setFolder(notebookId, folder) : null
      }),
    open: (notebookId: string, path: string, line: number) =>
      attempt(() => store.open(notebookId, path, line)),
  }
}
