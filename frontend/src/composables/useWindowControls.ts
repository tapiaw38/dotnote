import { storeToRefs } from 'pinia'
import { onMounted } from 'vue'
import { desktopService } from '../services/desktop/desktopService'
import { useUiStore } from '../stores/uiStore'

export function useWindowControls() {
  const ui = useUiStore()
  const { maximized } = storeToRefs(ui)

  onMounted(async () => {
    ui.maximized = await desktopService.isMaximized()
  })

  function minimize() {
    desktopService.minimize()
  }

  function toggleMaximize() {
    desktopService.toggleMaximize()
    ui.maximized = !ui.maximized
  }

  function close() {
    desktopService.quit()
  }

  return { maximized, minimize, toggleMaximize, close }
}
