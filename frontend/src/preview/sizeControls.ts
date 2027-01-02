type Options = {
  host: HTMLElement
  target: HTMLElement
  openLabel: string
  resizable: boolean
  onSize: (width: string) => void
  onOpen: () => void
  onClose?: () => void
}

const presets = [
  { label: 'Auto', width: '' },
  { label: 'Small', width: 'w:240' },
  { label: 'Half', width: 'w:50%' },
  { label: 'Full', width: 'w:100%' },
]

export function sizeControls(options: Options): () => void {
  const { host, target, onSize, onOpen, onClose } = options
  const oldPosition = host.style.position
  if (getComputedStyle(host).position === 'static')
    host.style.position = 'relative'
  const bar = document.createElement('div')
  bar.className = 'dn-image-toolbar dn-image-controls'
  bar.setAttribute('role', 'toolbar')
  bar.setAttribute('aria-label', 'Image size')
  bar.addEventListener('mousedown', (event) => event.preventDefault())
  let closed = false
  let cancelDrag: () => void = () => undefined
  const close = () => {
    if (closed) return
    closed = true
    cancelDrag()
    document.removeEventListener('pointerdown', outside, true)
    document.removeEventListener('keydown', key, true)
    document.removeEventListener('scroll', scroll, true)
    window.removeEventListener('resize', close)
    bar.remove()
    handle?.remove()
    host.style.position = oldPosition
    onClose?.()
  }
  for (const preset of presets) {
    const button = document.createElement('button')
    button.type = 'button'
    button.textContent = preset.label
    button.addEventListener('click', () => {
      onSize(preset.width)
      close()
    })
    bar.append(button)
  }
  const open = document.createElement('button')
  open.type = 'button'
  open.textContent = options.openLabel
  open.addEventListener('click', () => {
    onOpen()
    close()
  })
  bar.append(open)
  host.append(bar)
  const handle = options.resizable ? document.createElement('button') : null
  if (handle) {
    handle.type = 'button'
    handle.className = 'dn-image-resize'
    handle.setAttribute('aria-label', 'Resize image')
    host.append(handle)
  }
  const position = () => {
    const box = target.getBoundingClientRect()
    const root = host.getBoundingClientRect()
    const originX = root.left - host.scrollLeft
    const originY = root.top - host.scrollTop
    let top = 0
    let bottom = innerHeight
    let left = 0
    let right = innerWidth
    for (
      let parent: HTMLElement | null = host;
      parent;
      parent = parent.parentElement
    ) {
      const style = getComputedStyle(parent)
      const bounds = parent.getBoundingClientRect()
      if (/(auto|scroll|hidden|clip)/.test(style.overflowY)) {
        top = Math.max(top, bounds.top)
        bottom = Math.min(bottom, bounds.bottom)
      }
      if (/(auto|scroll|hidden|clip)/.test(style.overflowX)) {
        left = Math.max(left, bounds.left)
        right = Math.min(right, bounds.right)
      }
    }
    bar.style.maxWidth = `${Math.max(0, right - left)}px`
    const height = bar.getBoundingClientRect().height
    const below = box.bottom + height <= bottom || box.top - height < top
    const beside = below ? box.bottom : box.top - height
    const visible = Math.max(top, Math.min(beside, bottom - height))
    bar.style.top = `${visible - originY}px`
    bar.style.left = `${Math.max(left, Math.min(box.left, right - bar.offsetWidth)) - originX}px`
    if (handle) {
      handle.style.left = `${box.right - originX}px`
      handle.style.top = `${box.bottom - originY}px`
    }
  }
  position()
  handle?.addEventListener('pointerdown', (event) => {
    if (event.button !== 0) return
    event.preventDefault()
    event.stopPropagation()
    const initial = target.style.width
    const height = target.style.height
    const ratio = target.style.aspectRatio
    const start = target.getBoundingClientRect().width
    const max = host.getBoundingClientRect().width
    const x = event.clientX
    let spec = ''
    const move = (e: PointerEvent) => {
      const width = Math.max(1, Math.min(max, start + e.clientX - x))
      const percent = Math.max(
        25,
        Math.min(100, Math.round((width / max) * 4) * 25),
      )
      spec = e.shiftKey
        ? `w:${percent}%`
        : `w:${Math.max(1, Math.round(width))}`
      target.style.width = e.shiftKey ? `${percent}%` : `${width}px`
      target.style.height = 'auto'
      target.style.aspectRatio = 'auto'
      position()
    }
    const finish = (commit: boolean) => {
      window.removeEventListener('pointermove', move)
      window.removeEventListener('pointerup', up)
      window.removeEventListener('pointercancel', cancel)
      target.style.width = initial
      target.style.height = height
      target.style.aspectRatio = ratio
      cancelDrag = () => undefined
      if (commit && spec) onSize(spec)
      close()
    }
    const up = () => finish(true)
    const cancel = () => finish(false)
    cancelDrag = cancel
    window.addEventListener('pointermove', move)
    window.addEventListener('pointerup', up, { once: true })
    window.addEventListener('pointercancel', cancel, { once: true })
  })
  const outside = (event: Event) => {
    if (!host.contains(event.target as Node)) close()
  }
  const key = (event: KeyboardEvent) => {
    if (event.key === 'Escape') {
      event.preventDefault()
      event.stopPropagation()
      close()
    }
  }
  const opened = target.getBoundingClientRect()
  const scroll = () => {
    const now = target.getBoundingClientRect()
    if (Math.hypot(now.left - opened.left, now.top - opened.top) > 24) close()
  }
  document.addEventListener('pointerdown', outside, true)
  document.addEventListener('keydown', key, true)
  document.addEventListener('scroll', scroll, true)
  window.addEventListener('resize', close)
  return close
}
