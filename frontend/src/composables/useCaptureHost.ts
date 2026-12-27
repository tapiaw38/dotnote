import { onBeforeUnmount, onMounted, watch } from 'vue'
import { captureHostService } from '../services/capture/captureHostService'
import { useLibrary } from './useLibrary'
import { useNoteList } from './useNoteList'

export function useCaptureHost() {
  const { reload } = useLibrary()
  const { notebookId, workspaceId } = useNoteList()
  let stop: (() => void) | undefined

  watch(
    () => notebookId.value ?? workspaceId.value,
    (id) => void captureHostService.setNotebook(id).catch(() => undefined),
    { immediate: true },
  )

  onMounted(() => {
    stop = captureHostService.onSaved(
      () => void reload().catch(() => undefined),
    )
  })
  onBeforeUnmount(() => stop?.())
}
