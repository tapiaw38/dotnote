import { onBeforeUnmount, onMounted, watch } from 'vue'
import { lifecycleService } from '../services/bridge/lifecycleService'
import { useUiStore } from '../stores/uiStore'

export function useSystemBars() {
  const ui = useUiStore()
  const system = window.matchMedia('(prefers-color-scheme: dark)')

  function apply() {
    const dark = ui.theme === 'system' ? system.matches : ui.theme === 'dark'
    void lifecycleService.setBars(dark).catch(() => undefined)
  }

  watch(() => ui.theme, apply)
  onMounted(() => {
    system.addEventListener('change', apply)
    apply()
  })
  onBeforeUnmount(() => system.removeEventListener('change', apply))
}
