import { computed, onBeforeUnmount, onMounted, ref, type Ref } from 'vue'
import { useUiStore } from '../stores/uiStore'
import type { PaneName } from '../types/layout'

const limits: Record<PaneName, { min: number; max: number }> = {
  sidebar: { min: 150, max: 420 },
  list: { min: 180, max: 480 },
}

export function usePaneLayout(
  app: Ref<HTMLElement | null>,
  sidebar: () => HTMLElement | null | undefined,
  list: () => HTMLElement | null | undefined,
) {
  const ui = useUiStore()
  const resizing = ref<PaneName | null>(null)
  const appWidth = ref(0)
  const sidebarWidth = ref(0)
  const listWidth = ref(0)
  let observer: ResizeObserver | undefined
  let drag: { pane: PaneName; x: number; width: number } | undefined

  const style = computed(() => ({
    ...(ui.widths.sidebar !== null && {
      '--sidebar-preferred': `${ui.widths.sidebar}px`,
    }),
    ...(ui.widths.list !== null && {
      '--list-preferred': `${ui.widths.list}px`,
    }),
  }))

  const widthOf = (pane: PaneName) =>
    pane === 'sidebar' ? sidebarWidth.value : listWidth.value
  const maximum = (pane: PaneName) =>
    Math.max(
      limits[pane].min,
      Math.min(
        limits[pane].max,
        appWidth.value - 340 - (pane === 'list' ? sidebarWidth.value : 180),
      ),
    )

  function change(pane: PaneName, value: number) {
    ui.setWidth(
      pane,
      Math.round(Math.max(limits[pane].min, Math.min(value, maximum(pane)))),
    )
  }

  function start(pane: PaneName, event: PointerEvent) {
    if (event.button !== 0 || drag) return
    drag = { pane, x: event.clientX, width: widthOf(pane) }
    resizing.value = pane
    ;(event.currentTarget as HTMLElement).setPointerCapture?.(event.pointerId)
    event.preventDefault()
  }

  function move(event: PointerEvent) {
    if (drag) change(drag.pane, drag.width + event.clientX - drag.x)
  }

  function end() {
    drag = undefined
    resizing.value = null
  }

  function reset(pane: PaneName) {
    ui.setWidth(pane, null)
  }

  function key(pane: PaneName, event: KeyboardEvent) {
    const step = event.shiftKey ? 32 : 8
    const next = {
      ArrowLeft: widthOf(pane) - step,
      ArrowRight: widthOf(pane) + step,
      Home: limits[pane].min,
      End: maximum(pane),
    }[event.key]
    if (next === undefined) return
    event.preventDefault()
    change(pane, next)
  }

  function measure() {
    appWidth.value = app.value?.clientWidth ?? 0
    sidebarWidth.value = Math.round(
      sidebar()?.getBoundingClientRect().width ?? 0,
    )
    listWidth.value = Math.round(list()?.getBoundingClientRect().width ?? 0)
  }

  onMounted(() => {
    observer = new ResizeObserver(measure)
    for (const element of [app.value, sidebar(), list()]) {
      if (element) observer.observe(element)
    }
    window.addEventListener('pointermove', move)
    window.addEventListener('pointerup', end, true)
    window.addEventListener('pointercancel', end, true)
    window.addEventListener('blur', end)
    measure()
  })

  onBeforeUnmount(() => {
    observer?.disconnect()
    window.removeEventListener('pointermove', move)
    window.removeEventListener('pointerup', end, true)
    window.removeEventListener('pointercancel', end, true)
    window.removeEventListener('blur', end)
  })

  return {
    style,
    resizing,
    limits,
    widthOf,
    maximum,
    start,
    reset,
    key,
  }
}
