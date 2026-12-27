import { storeToRefs } from 'pinia'
import { computed, onBeforeUnmount, watch } from 'vue'
import { libraryService } from '../services/library/libraryService'
import { useBacklinkStore } from '../stores/backlinkStore'
import { useLibraryStore } from '../stores/libraryStore'
import { useNoteListStore } from '../stores/noteListStore'
import { useUiStore } from '../stores/uiStore'
import { errorMessage } from '../utils/errors'

const loadDelay = 300

export function useBacklinks() {
  const library = useLibraryStore(libraryService)()
  const list = useNoteListStore(libraryService)()
  const store = useBacklinkStore(libraryService)()
  const ui = useUiStore()
  const { noteId, items } = storeToRefs(store)

  const current = computed(() =>
    noteId.value === list.noteId ? items.value : [],
  )
  const ready = computed(
    () => noteId.value !== null && noteId.value === list.noteId,
  )

  async function load(id: string) {
    try {
      await store.load(id)
    } catch (error) {
      ui.error = errorMessage(error)
    }
  }

  function follow() {
    let timer: ReturnType<typeof setTimeout> | undefined
    watch(
      () => [list.noteId, library.revision] as const,
      ([id], previous) => {
        clearTimeout(timer)
        if (id !== previous?.[0]) store.reset()
        if (id) timer = setTimeout(() => void load(id), loadDelay)
      },
      { immediate: true },
    )
    onBeforeUnmount(() => clearTimeout(timer))
  }

  return { backlinks: current, ready, load, follow }
}
