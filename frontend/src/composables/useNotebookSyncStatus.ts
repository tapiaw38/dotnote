import { onMounted, reactive, ref } from 'vue'
import type { FolderBinding, FolderCandidate } from '../types/folderSync'
import { useFolderSync } from './useFolderSync'

export function useNotebookSyncStatus(notebookId: () => string) {
  const sync = reactive(useFolderSync())
  const candidates = ref<FolderCandidate[]>([])
  const binding = ref<FolderBinding | null>(null)
  const syncText = ref('Checking folder sync…')
  const syncKnown = ref(false)

  onMounted(async () => {
    try {
      const items = await sync.status()
      binding.value =
        items.find((item) => item.notebookId === notebookId()) ?? null
      syncKnown.value = true
      syncText.value =
        binding.value?.state === 'paused'
          ? `⚠ Sync paused · folder not found: ${binding.value.folder}`
          : binding.value?.lastError
            ? `⚠ Sync failed · ${binding.value.lastError}`
            : binding.value
              ? `● Sync enabled${binding.value.conflicts ? ` · ${binding.value.conflicts} conflict(s)` : ''} · ${binding.value.folder}`
              : '○ Sync is off.'
      if (binding.value && binding.value.state !== 'active')
        candidates.value = await sync.suggest(notebookId())
    } catch {
      syncText.value = 'Sync status unavailable.'
    }
  })

  return { sync, candidates, binding, syncText, syncKnown }
}
