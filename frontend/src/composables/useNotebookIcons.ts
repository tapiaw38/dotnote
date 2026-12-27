import { storeToRefs } from 'pinia'
import { iconService } from '../services/icons/iconService'
import { useIconStore } from '../stores/iconStore'
import { useUiStore } from '../stores/uiStore'
import { errorMessage } from '../utils/errors'

export function useNotebookIcons() {
  const store = useIconStore(iconService)()
  const ui = useUiStore()
  const { catalog } = storeToRefs(store)

  async function load() {
    try {
      await store.load()
    } catch (error) {
      ui.error = errorMessage(error)
    }
  }

  return { catalog, load }
}
