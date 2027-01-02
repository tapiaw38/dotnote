import type { Ref } from 'vue'

export function useSheetSwipe(
  sheet: Ref<HTMLElement | null>,
  close: () => void,
  locked: () => boolean = () => false,
) {
  let start: { x: number; y: number } | null = null
  let samples: { y: number; at: number }[] = []
  let dragging = false
  let distance = 0

  function reset() {
    const el = sheet.value
    if (el) {
      el.style.removeProperty('transition')
      el.style.removeProperty('transform')
    }
    start = null
    samples = []
    dragging = false
    distance = 0
  }

  function onTouchstart(event: TouchEvent) {
    reset()
    const el = sheet.value
    if (
      !document.documentElement.classList.contains('mobile-app') ||
      !el ||
      locked() ||
      event.touches.length !== 1 ||
      el.matches(
        ':has(.template-picker, .link-picker, .revision-list, .ai-edit)',
      )
    )
      return
    const touch = event.touches[0]
    start = { x: touch.clientX, y: touch.clientY }
    samples = [{ y: touch.clientY, at: event.timeStamp }]
  }

  function onTouchmove(event: TouchEvent) {
    if (!start || !sheet.value || locked() || event.touches.length !== 1) return
    const touch = event.touches[0]
    const dy = touch.clientY - start.y
    const dx = touch.clientX - start.x
    while (samples.length > 1 && event.timeStamp - samples[0].at >= 80)
      samples.shift()
    samples.push({ y: touch.clientY, at: event.timeStamp })
    if (!dragging) {
      if (Math.max(Math.abs(dx), Math.abs(dy)) < 10) return
      if (dy <= 0 || Math.abs(dx) >= dy) {
        start = null
        return
      }
      dragging = true
    }
    if (event.cancelable) event.preventDefault()
    distance = Math.max(0, dy)
    sheet.value.style.transition = 'none'
    sheet.value.style.transform = `translateY(${distance}px)`
  }

  function onTouchend(event: TouchEvent) {
    if (!start) return
    while (samples.length > 1 && event.timeStamp - samples[0].at >= 80)
      samples.shift()
    const first = samples[0]
    const last = samples[samples.length - 1]
    const speed =
      event.timeStamp - last.at < 80
        ? (last.y - first.y) / Math.max(1, last.at - first.at)
        : 0
    const shouldClose =
      event.type === 'touchend' &&
      dragging &&
      !locked() &&
      (distance > (sheet.value?.offsetHeight ?? Infinity) * 0.25 ||
        (distance > 20 && speed > 0.3))
    reset()
    if (shouldClose) close()
  }

  return {
    touchstart: onTouchstart,
    touchmove: onTouchmove,
    touchend: onTouchend,
    touchcancel: onTouchend,
  }
}
