import { onMounted, onUnmounted, ref } from 'vue'
import { desktopService } from '../services/desktop/desktopService'
import { useWindowControls } from './useWindowControls'

export function useDesktop() {
  const profilePath = ref('Loading profile…')
  const droppedPaths = ref<string[]>([])
  const { maximized, minimize, toggleMaximize, close } = useWindowControls()
  let unsubscribeDrop: (() => void) | undefined

  onMounted(async () => {
    unsubscribeDrop = desktopService.onFileDrop(
      (_x, _y, paths) => (droppedPaths.value = paths),
    )
    profilePath.value = await desktopService.profilePath()
  })
  onUnmounted(() => {
    unsubscribeDrop?.()
    desktopService.offFileDrop()
  })

  return {
    profilePath,
    droppedPaths,
    maximized,
    minimize,
    toggleMaximize,
    quit: close,
  }
}
