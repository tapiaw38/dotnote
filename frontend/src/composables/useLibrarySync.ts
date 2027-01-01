import { retryFailedMedia } from '../editor/imageRetry'
import { onBeforeUnmount, onMounted } from 'vue'
import { folderSyncService } from '../services/folderSync/folderSyncService'
import { libraryService } from '../services/library/libraryService'
import { useUiStore } from '../stores/uiStore'
import { useFolderSync } from './useFolderSync'
import { useLibrary } from './useLibrary'
import { useUiStatePersistence } from './useUiStatePersistence'
import { useExternalNoteLinks } from './useExternalNoteLinks'

export function useLibrarySync() {
  const { refreshExternal } = useLibrary()
  const persistence = useUiStatePersistence()
  const links = useExternalNoteLinks()
  const ui = useUiStore()
  let stopIndex: (() => void) | undefined
  const { refresh: refreshBindings } = useFolderSync()
  let stop: (() => void) | undefined
  let stopState: (() => void) | undefined
  let stopChanged: (() => void) | undefined
  let retry: ReturnType<typeof setTimeout> | undefined
  let running = false
  let queued = false
  let disposed = false

  async function refresh() {
    if (disposed || running) return
    clearTimeout(retry)
    queued = false
    running = true
    const applied = await refreshExternal()
    running = false
    if (!disposed && (queued || !applied)) {
      retry = setTimeout(() => void refresh(), applied ? 0 : 350)
    }
  }

  onMounted(() => {
    links.listen()
    const changed = () => {
      queued = true
      retryFailedMedia()
      void refresh()
    }
    stop = folderSyncService.onImport(changed)
    stopChanged = libraryService.onChanged(changed)
    stopState = folderSyncService.onState(() => void refreshBindings())
    stopIndex = libraryService.onIndexDisabled((message) => ui.warn(message))
    void libraryService
      .indexStatus()
      .then((message) => {
        if (message) ui.warn(message)
      })
      .catch(() => undefined)
    void refreshBindings()
    void persistence
      .start()
      .then(links.markReady)
      .catch(() => undefined)
  })
  onBeforeUnmount(() => {
    disposed = true
    links.dispose()
    stop?.()
    stopState?.()
    stopIndex?.()
    stopChanged?.()
    clearTimeout(retry)
  })
}
