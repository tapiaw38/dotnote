import { computed, ref } from 'vue'
import { storeToRefs } from 'pinia'
import { useMobileStore } from '../stores/mobileStore'

const slop = 10
const flick = 0.3
const speedWindow = 80

export function useDrawerSwipe() {
  const mobile = useMobileStore()
  const { drawerOpen } = storeToRefs(mobile)
  const progress = ref<number | null>(null)
  let start: { x: number; y: number; width: number } | null = null
  let samples: { x: number; at: number }[] = []

  function place(x: number) {
    if (!start) return 0
    const from = drawerOpen.value ? 1 : 0
    return Math.min(1, Math.max(0, from + (x - start.x) / start.width))
  }

  function onTouchStart(event: TouchEvent) {
    start = null
    progress.value = null
    const target = event.target
    if (event.touches.length !== 1 || !(target instanceof Element)) return
    const area = drawerOpen.value ? '.m-drawer, .m-scrim' : '.m-list'
    if (
      !target.closest(area) ||
      target.closest('dialog, [popover], .dn-select-panel, .dn-action-root')
    )
      return
    const shell = event.currentTarget as HTMLElement
    const width = shell.querySelector<HTMLElement>('.m-drawer')?.offsetWidth
    if (!width) return
    const { clientX: x, clientY: y } = event.touches[0]
    start = { x, y, width }
    samples = [{ x, at: event.timeStamp }]
  }

  function onTouchMove(event: TouchEvent) {
    if (!start) return
    const { clientX, clientY } = event.touches[0]
    const across = clientX - start.x
    if (progress.value === null) {
      const down = Math.abs(clientY - start.y)
      if (Math.max(Math.abs(across), down) < slop) return
      const opens = drawerOpen.value ? across < 0 : across > 0
      if (!opens || Math.abs(across) <= down) {
        start = null
        return
      }
    }
    if (event.cancelable) event.preventDefault()
    while (samples.length > 1 && event.timeStamp - samples[1].at >= speedWindow)
      samples.shift()
    samples.push({ x: clientX, at: event.timeStamp })
    progress.value = place(clientX)
  }

  function onTouchEnd(event: TouchEvent) {
    const dragged = progress.value !== null && event.type === 'touchend'
    const { clientX } = event.changedTouches[0]
    const reached = place(clientX)
    const [first] = samples
    start = null
    progress.value = null
    if (!dragged) return
    const speed = (clientX - first.x) / Math.max(1, event.timeStamp - first.at)
    const open = Math.abs(speed) > flick ? speed > 0 : reached > 0.5
    if (open) mobile.openDrawer()
    else mobile.closeDrawer()
  }

  return {
    dragging: computed(() => progress.value !== null),
    style: computed(() =>
      progress.value === null ? undefined : { '--drawer': progress.value },
    ),
    onTouchStart,
    onTouchMove,
    onTouchEnd,
  }
}
