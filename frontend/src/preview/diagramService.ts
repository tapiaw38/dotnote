import { diagnosticText } from '../utils/errors'
const cache = new Map<string, string>()

type MermaidRenderer = (
  source: string,
  dark: boolean,
) => Promise<{ svg: string }>

let loader: Promise<MermaidRenderer> | undefined

function load() {
  loader ??= import('./mermaidRenderer').then((module) => module.renderDiagram)
  return loader
}

function diagramError(message: string) {
  const paragraph = document.createElement('p')
  paragraph.className = 'mermaid-error'
  paragraph.textContent = `Diagram error: ${message.split('\n')[0].slice(0, 200)}`
  return paragraph
}

const frameCsp =
  "default-src 'none'; img-src data:; style-src 'unsafe-inline'; font-src 'none'; connect-src 'none'; script-src 'none'; frame-src 'none'; object-src 'none'; media-src 'none'; worker-src 'none'; form-action 'none'; base-uri 'none'"

function cssToken(value: string) {
  return value.replace(/[^\w\s"',.-]/g, '')
}

function svgBox(svg: string) {
  const parts = /viewBox="([^"]+)"/
    .exec(svg)?.[1]
    .trim()
    .split(/[\s,]+/)
    .map(Number)
  if (parts?.length === 4 && parts[2] > 0 && parts[3] > 0) {
    return { width: parts[2], height: parts[3] }
  }
  return { width: 320, height: 180 }
}

export function diagramFrame(svg: string, fill = false) {
  const { width, height } = svgBox(svg)
  const scheme = cssToken(
    getComputedStyle(document.documentElement).colorScheme || 'light',
  )
  const font = cssToken(
    getComputedStyle(document.body).fontFamily || 'sans-serif',
  )
  const iframe = document.createElement('iframe')
  iframe.setAttribute('sandbox', '')
  iframe.referrerPolicy = 'no-referrer'
  iframe.title = 'Diagram'
  iframe.tabIndex = -1
  iframe.style.width = '100%'
  iframe.style.maxWidth = fill ? '100%' : `${width}px`
  iframe.style.aspectRatio = `${width} / ${height}`
  iframe.style.height = 'auto'
  iframe.style.border = '0'
  iframe.style.pointerEvents = 'none'
  iframe.style.background = 'transparent'
  iframe.srcdoc = `<!doctype html><meta charset="utf-8"><meta http-equiv="Content-Security-Policy" content="${frameCsp}"><style>html,body{margin:0;background:transparent;color-scheme:${scheme};font-family:${font}}svg{display:block;${fill ? 'width:100%!important;max-width:100%!important' : 'max-width:100%'};height:auto}</style>${svg}`
  return iframe
}

function attachPanZoom(box: HTMLElement) {
  let scale = 1
  let tx = 0
  let ty = 0
  let dragging = false
  let sx = 0
  let sy = 0
  const apply = () => {
    const target = box.querySelector<HTMLElement>('iframe, svg')
    if (target) {
      target.style.transformOrigin = '0 0'
      target.style.transform = `translate(${tx}px, ${ty}px) scale(${scale})`
    }
  }
  box.style.overflow = 'auto'
  box.addEventListener('wheel', (event) => {
    if (!event.ctrlKey && !event.metaKey) return
    event.preventDefault()
    scale = Math.max(0.25, Math.min(4, scale * (event.deltaY < 0 ? 1.1 : 0.9)))
    apply()
  })
  box.addEventListener('pointerdown', (event) => {
    if (
      event.button !== 0 ||
      (event.target instanceof Element &&
        event.target.closest('.dn-image-controls, .dn-image-resize'))
    )
      return
    dragging = true
    sx = event.clientX - tx
    sy = event.clientY - ty
    box.setPointerCapture?.(event.pointerId)
  })
  box.addEventListener('pointermove', (event) => {
    if (!dragging) return
    tx = event.clientX - sx
    ty = event.clientY - sy
    apply()
  })
  box.addEventListener('pointerup', () => (dragging = false))
  box.addEventListener('pointercancel', () => (dragging = false))
}

export const diagramService = {
  async renderSvg(source: string, dark: boolean) {
    const engine = await load()
    const key = `${dark}|${source}`
    let svg = cache.get(key)
    if (svg === undefined) {
      svg = (await engine(source, dark)).svg
      if (cache.size >= 50) cache.delete(cache.keys().next().value as string)
      cache.set(key, svg)
    }
    return svg
  },
  async render(root: HTMLElement, stillCurrent: () => boolean = () => true) {
    const blocks = [
      ...root.querySelectorAll<HTMLElement>('pre > code.language-mermaid'),
    ]
    if (!blocks.length) return
    const dark =
      getComputedStyle(document.documentElement).colorScheme === 'dark'
    for (const code of blocks) {
      const pre = code.parentElement
      if (!stillCurrent() || !pre?.isConnected) return
      const source = code.textContent ?? ''
      try {
        const svg = await diagramService.renderSvg(source, dark)
        if (!stillCurrent() || !pre.isConnected) return
        const box = document.createElement('div')
        box.className = 'mermaid-diagram'
        box.dataset.mermaidSource = source
        for (const name of ['data-md-start', 'data-md-end', 'data-width']) {
          const value = pre.getAttribute(name)
          if (value !== null) box.setAttribute(name, value)
        }
        const width = box.dataset.width ?? ''
        const sized =
          /^\d{1,4}%?$/.test(width) &&
          Number.parseInt(width) > 0 &&
          (!width.endsWith('%') || Number.parseInt(width) <= 100)
        box.append(diagramFrame(svg, sized))
        if (sized) {
          box.style.width = width.endsWith('%') ? width : `${width}px`
          box.style.maxWidth = '100%'
        }
        box.setAttribute('role', 'img')
        box.setAttribute('aria-label', 'Diagram')
        attachPanZoom(box)
        pre.replaceWith(box)
      } catch (error) {
        if (!stillCurrent() || !pre.isConnected) return
        pre.before(diagramError(diagnosticText(error)))
      }
    }
  },
}
