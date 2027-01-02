import { freshImage, retryImageEvent } from './imageRetry'
import { EditorView, WidgetType } from '@codemirror/view'
import { applyImageSize } from './imageSize'
import { remoteImageBox } from '../preview/remoteImages'
import { imageControls } from './imageToolbar'

const controls = new WeakMap<HTMLElement, () => void>()

export class ImageWidget extends WidgetType {
  constructor(
    readonly src: string,
    readonly alt: string,
    readonly width: string,
    readonly height: string,
    readonly source: string,
    readonly ordinal: number,
    readonly open?: (src: string, alt: string) => void,
  ) {
    super()
  }
  eq(other: ImageWidget) {
    return (
      other instanceof ImageWidget &&
      other.src === this.src &&
      other.alt === this.alt &&
      other.width === this.width &&
      other.height === this.height &&
      other.source === this.source &&
      other.ordinal === this.ordinal
    )
  }
  ignoreEvent() {
    return true
  }
  destroy(dom: HTMLElement) {
    controls.get(dom)?.()
    controls.delete(dom)
  }
  toDOM(view: EditorView) {
    const wrap = document.createElement('div')
    wrap.className = 'cm-image-widget'
    wrap.contentEditable = 'false'
    controls.set(
      wrap,
      imageControls(view, wrap, this.ordinal, this.source, this.open),
    )
    const measure = () => view.requestMeasure()
    const mount = (src: string) => {
      const img = document.createElement('img')
      img.className = 'cm-image-widget-img'
      img.alt = this.alt
      img.src = src
      applyImageSize(img, this.width, this.height)
      img.addEventListener('load', measure)
      img.addEventListener('error', () => {
        wrap.classList.add('is-missing')
        img.remove()
        measure()
      })
      img.addEventListener('dblclick', (event) => {
        event.preventDefault()
        event.stopPropagation()
        this.open?.(img.getAttribute('src') ?? this.src, this.alt)
      })
      wrap.append(img)
    }
    mount(
      this.src.startsWith('/linked-media')
        ? `${this.src}&t=${Date.now()}`
        : this.src,
    )
    wrap.addEventListener(retryImageEvent, () => {
      if (!this.src.startsWith('/media/')) return
      wrap.classList.remove('is-missing')
      mount(freshImage(this.src))
    })
    return wrap
  }
}

export class RemoteWidget extends WidgetType {
  constructor(
    readonly noteId: string,
    readonly url: URL,
    readonly alt: string,
    readonly width: string,
    readonly height: string,
    readonly source: string,
    readonly ordinal: number,
    readonly open?: (src: string, alt: string) => void,
  ) {
    super()
  }
  eq(other: RemoteWidget) {
    return (
      other instanceof RemoteWidget &&
      other.noteId === this.noteId &&
      other.url.href === this.url.href &&
      other.alt === this.alt &&
      other.width === this.width &&
      other.height === this.height &&
      other.source === this.source &&
      other.ordinal === this.ordinal
    )
  }
  ignoreEvent() {
    return true
  }
  destroy(dom: HTMLElement) {
    controls.get(dom)?.()
    controls.delete(dom)
  }
  toDOM(view: EditorView) {
    const wrap = document.createElement('div')
    wrap.className = 'cm-image-widget'
    wrap.contentEditable = 'false'
    controls.set(
      wrap,
      imageControls(view, wrap, this.ordinal, this.source, this.open),
    )
    wrap.append(
      remoteImageBox({
        noteId: this.noteId,
        url: this.url,
        alt: this.alt,
        width: this.width,
        height: this.height,
        resized: () => view.requestMeasure(),
      }),
    )
    wrap.addEventListener('dblclick', (event) => {
      if (!(event.target instanceof HTMLImageElement)) return
      event.preventDefault()
      event.stopPropagation()
      this.open?.(event.target.src, this.alt)
    })
    return wrap
  }
}
