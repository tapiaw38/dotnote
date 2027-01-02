import { applyImageSize } from '../editor/imageSize'

type Remote = {
  state: 'loading' | 'loaded' | 'failed'
  image?: HTMLImageElement
}

const remotes = new Map<string, Remote>()
const painters = new WeakMap<Element, () => void>()

export function remoteAddress(written: string): URL | null {
  if (!/^https:\/\//i.test(written)) return null
  try {
    const url = new URL(written)
    url.username = ''
    url.password = ''
    return url.protocol === 'https:' && url.host ? url : null
  } catch {
    return null
  }
}

export function unescapeDestination(raw: string) {
  const decoder = document.createElement('textarea')
  return raw
    .replace(/\\([!-/:-@[-`{-~])/g, '$1')
    .replace(/&(#\d+|#x[0-9a-f]+|[a-z][a-z0-9]*);/gi, (entity) => {
      decoder.innerHTML = entity
      return decoder.value
    })
}

function newImage(src: string) {
  const image = new Image()
  image.referrerPolicy = 'no-referrer'
  image.src = src
  return image
}

function repaint(key: string) {
  for (const box of document.querySelectorAll<HTMLElement>('.dn-remote-image'))
    if (box.dataset.key === key) painters.get(box)?.()
}

function load(key: string, src: string) {
  const current = remotes.get(key)
  if (current && current.state !== 'failed') return
  const image = newImage(src)
  const remote: Remote = { state: 'loading', image }
  remotes.set(key, remote)
  const settle = (state: Remote['state']) => {
    remote.state = state
    repaint(key)
  }
  image.addEventListener('load', () => settle('loaded'))
  image.addEventListener('error', () => settle('failed'))
  repaint(key)
}

function text(tag: string, className: string, value: string) {
  const element = document.createElement(tag)
  element.className = className
  element.textContent = value
  return element
}

export function remoteImageBox(options: {
  noteId: string
  url: URL
  alt: string
  width: string
  height: string
  resized?: () => void
  marker?: HTMLElement
}) {
  const { noteId, url, alt, width, height, resized, marker } = options
  const key = `${noteId}\n${url.href}`
  const box = document.createElement('span')
  box.className = 'dn-remote-image'
  box.dataset.key = key
  for (const name of ['data-md-start', 'data-md-end', 'data-width']) {
    const value = marker?.getAttribute(name)
    if (value !== null && value !== undefined) box.setAttribute(name, value)
  }
  const paint = () => {
    const state = remotes.get(key)?.state
    box.dataset.state = state ?? 'blocked'
    if (state === 'loaded') {
      const image = newImage(url.href)
      image.className = 'dn-remote-img'
      image.alt = alt
      applyImageSize(image, width, height)
      if (resized) image.addEventListener('load', resized)
      box.replaceChildren(image)
    } else {
      const button = document.createElement('button')
      button.type = 'button'
      button.textContent = state === 'loading' ? 'Loading…' : 'Load image'
      button.disabled = state === 'loading'
      button.addEventListener('mousedown', (event) => event.preventDefault())
      button.addEventListener('click', (event) => {
        event.preventDefault()
        event.stopPropagation()
        load(key, url.href)
      })
      box.replaceChildren(
        ...(alt ? [text('span', 'dn-remote-alt', alt)] : []),
        text('span', 'dn-remote-host', url.host),
        button,
        ...(state === 'failed'
          ? [text('span', 'dn-remote-failed', 'Could not load the image.')]
          : []),
      )
    }
    resized?.()
  }
  painters.set(box, paint)
  paint()
  return box
}
