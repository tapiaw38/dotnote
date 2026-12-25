import { ref } from 'vue'
import { systemShortcutsService } from '../services/shortcuts/systemShortcutsService'
import type { SystemShortcutsStatus } from '../types/shortcuts'

export function useSystemShortcuts() {
  const status = ref<SystemShortcutsStatus | null>(null)

  return {
    status,
    load: async () => {
      status.value = await systemShortcutsService.get()
    },
    register: async (showHide: string, quickNote: string) => {
      status.value = await systemShortcutsService.register(showHide, quickNote)
    },
  }
}
