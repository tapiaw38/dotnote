type Report = (visible: boolean) => void

type Tracker = {
  watched: Map<Element, Report>
  shown: Set<Element>
  frame: number
  schedule: () => void
  stop: () => void
}

const margin = 400
const trackers = new WeakMap<Element, Tracker>()

function firstBelow(items: HTMLCollection, top: number) {
  let low = 0
  let high = items.length
  while (low < high) {
    const middle = (low + high) >> 1
    if (items[middle].getBoundingClientRect().bottom < top) low = middle + 1
    else high = middle
  }
  return low
}

function update(root: Element, tracker: Tracker) {
  const box = root.getBoundingClientRect()
  const items = root.children
  const next = new Set<Element>()
  for (
    let index = firstBelow(items, box.top - margin);
    index < items.length &&
    items[index].getBoundingClientRect().top <= box.bottom + margin;
    index++
  )
    if (box.height) next.add(items[index])
  for (const element of tracker.shown)
    if (!next.has(element)) tracker.watched.get(element)?.(false)
  for (const element of next)
    if (!tracker.shown.has(element)) tracker.watched.get(element)?.(true)
  tracker.shown = new Set(
    [...next].filter((element) => tracker.watched.has(element)),
  )
}

function createTracker(root: Element) {
  const tracker: Tracker = {
    watched: new Map(),
    shown: new Set(),
    frame: 0,
    schedule() {
      tracker.frame ||= requestAnimationFrame(() => {
        tracker.frame = 0
        update(root, tracker)
      })
    },
    stop() {
      cancelAnimationFrame(tracker.frame)
      root.removeEventListener('scroll', tracker.schedule)
      resized.disconnect()
      changed.disconnect()
      trackers.delete(root)
    },
  }
  const resized = new ResizeObserver(tracker.schedule)
  const changed = new MutationObserver(tracker.schedule)
  root.addEventListener('scroll', tracker.schedule, { passive: true })
  resized.observe(root)
  changed.observe(root, { childList: true })
  trackers.set(root, tracker)
  return tracker
}

export function observeVisibility(
  element: Element,
  rootSelector: string,
  report: Report,
) {
  const root = element.closest(rootSelector)
  if (!root) {
    report(true)
    return () => undefined
  }
  const tracker = trackers.get(root) ?? createTracker(root)
  tracker.watched.set(element, report)
  tracker.schedule()
  return () => {
    tracker.watched.delete(element)
    tracker.shown.delete(element)
    if (!tracker.watched.size) tracker.stop()
  }
}
