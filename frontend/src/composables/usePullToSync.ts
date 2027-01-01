import { computed, ref, type Ref } from 'vue'

const trigger = 64
const limit = 96

export function usePullToSync(
  list: Ref<HTMLElement | null>,
  enabled: () => boolean,
  sync: () => Promise<unknown>,
) {
  const distance = ref(0)
  const running = ref(false)
  let start: { x: number; y: number } | null = null

  function onTouchStart(event: TouchEvent) {
    const ready =
      enabled() &&
      !running.value &&
      event.touches.length === 1 &&
      (list.value?.scrollTop ?? 1) <= 0
    const { clientX: x, clientY: y } = event.touches[0]
    start = ready ? { x, y } : null
  }

  function onTouchMove(event: TouchEvent) {
    if (!start) return
    const down = event.touches[0].clientY - start.y
    const aside = Math.abs(event.touches[0].clientX - start.x)
    if (down <= 0 || (distance.value === 0 && aside > down)) {
      start = distance.value ? start : null
      distance.value = 0
      return
    }
    if (event.cancelable) event.preventDefault()
    distance.value = Math.min(down / 2, limit)
  }

  async function onTouchEnd() {
    const pulled = distance.value >= trigger
    start = null
    distance.value = 0
    if (!pulled) return
    running.value = true
    try {
      await sync()
    } finally {
      running.value = false
    }
  }

  return {
    running,
    ready: computed(() => distance.value >= trigger),
    offset: computed(() => (running.value ? trigger / 1.5 : distance.value)),
    onTouchStart,
    onTouchMove,
    onTouchEnd,
  }
}
