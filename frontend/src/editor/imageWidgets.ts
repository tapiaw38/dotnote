import { syntaxTree } from '@codemirror/language'
import { RangeSetBuilder } from '@codemirror/state'
import {
  Decoration,
  EditorView,
  ViewPlugin,
  WidgetType,
  type DecorationSet,
  type ViewUpdate,
} from '@codemirror/view'
import { applyImageSize, parseImageAlt } from './imageSize'
import {
  remoteAddress,
  remoteImageBox,
  unescapeDestination,
} from '../preview/remoteImages'

const rasterAsset = /^dotnote-asset:([a-f0-9]{64}\.(?:png|jpg|gif|webp))$/i
const inCode = new Set(['FencedCode', 'CodeBlock', 'InlineCode'])

function relativeImage(path: string) {
  let decoded = path
  try {
    decoded = decodeURIComponent(path)
  } catch {
    decoded = path
  }
  return (
    !/^([a-z][a-z0-9+.-]*:|[/#?])/i.test(path) &&
    /\.(png|jpe?g|gif|webp)$/i.test(decoded)
  )
}

function imageSource(url: string, noteId: string | null): string | null {
  const path = url.replace(/^<|>$/g, '')
  const asset = rasterAsset.exec(path)
  if (asset) return `/media/${asset[1].toLowerCase()}`
  if (!noteId || !relativeImage(path)) return null
  return `/linked-media?note=${encodeURIComponent(noteId)}&src=${encodeURIComponent(path)}`
}

class ImageWidget extends WidgetType {
  constructor(
    readonly src: string,
    readonly alt: string,
    readonly width: string,
    readonly height: string,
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
      other.height === this.height
    )
  }
  ignoreEvent() {
    return true
  }
  toDOM(view: EditorView) {
    const wrap = document.createElement('div')
    wrap.className = 'cm-image-widget'
    wrap.contentEditable = 'false'
    const img = document.createElement('img')
    img.className = 'cm-image-widget-img'
    img.alt = this.alt
    img.src = this.src.startsWith('/linked-media')
      ? `${this.src}&t=${Date.now()}`
      : this.src
    const measure = () => view.requestMeasure()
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
    return wrap
  }
}

class RemoteWidget extends WidgetType {
  constructor(
    readonly noteId: string,
    readonly url: URL,
    readonly alt: string,
    readonly width: string,
    readonly height: string,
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
      other.height === this.height
    )
  }
  ignoreEvent() {
    return true
  }
  toDOM(view: EditorView) {
    const wrap = document.createElement('div')
    wrap.className = 'cm-image-widget'
    wrap.contentEditable = 'false'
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

function widgets(
  view: EditorView,
  noteId: string | null,
  open?: (src: string, alt: string) => void,
): DecorationSet {
  const builder = new RangeSetBuilder<Decoration>()
  const tree = syntaxTree(view.state)
  for (const { from, to } of view.visibleRanges) {
    tree.iterate({
      from,
      to,
      enter(node) {
        if (inCode.has(node.name)) return false
        if (node.name !== 'Image') return
        let url = ''
        tree.iterate({
          from: node.from,
          to: node.to,
          enter(child) {
            if (child.name === 'URL') {
              url = view.state.doc.sliceString(child.from, child.to)
              return false
            }
          },
        })
        const src = imageSource(url, noteId)
        const remote =
          src || !noteId
            ? null
            : remoteAddress(unescapeDestination(url.replace(/^<|>$/g, '')))
        if (!src && !remote) return false
        const raw =
          view.state.doc
            .sliceString(node.from, node.to)
            .match(/^!\[(.*?)]/)?.[1] ?? ''
        const { alt, width, height } = parseImageAlt(raw)
        const lineTo = view.state.doc.lineAt(node.from).to
        builder.add(
          lineTo,
          lineTo,
          Decoration.widget({
            block: false,
            side: 1,
            widget: src
              ? new ImageWidget(src, alt, width, height, open)
              : new RemoteWidget(noteId!, remote!, alt, width, height, open),
          }),
        )
        return false
      },
    })
  }
  return builder.finish()
}

export function inlineImageWidgets(
  noteId: () => string | null,
  open?: (src: string, alt: string) => void,
) {
  return ViewPlugin.fromClass(
    class {
      decorations: DecorationSet
      constructor(view: EditorView) {
        this.decorations = widgets(view, noteId(), open)
      }
      update(update: ViewUpdate) {
        if (
          update.docChanged ||
          update.viewportChanged ||
          syntaxTree(update.startState) !== syntaxTree(update.state)
        ) {
          this.decorations = widgets(update.view, noteId(), open)
        }
      }
    },
    { decorations: (plugin) => plugin.decorations },
  )
}
