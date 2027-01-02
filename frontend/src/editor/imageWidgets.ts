import { syntaxTree } from '@codemirror/language'
import { RangeSetBuilder } from '@codemirror/state'
import {
  Decoration,
  EditorView,
  ViewPlugin,
  type DecorationSet,
  type ViewUpdate,
} from '@codemirror/view'
import { imageLinePositions, parseImageAlt } from './imageSize'
import { remoteAddress, unescapeDestination } from '../preview/remoteImages'
import { inCode, imageSource } from './imageSources'
import { ImageWidget, RemoteWidget } from './imageWidgetTypes'

function widgets(
  view: EditorView,
  noteId: string | null,
  open?: (src: string, alt: string) => void,
): DecorationSet {
  const builder = new RangeSetBuilder<Decoration>()
  const tree = syntaxTree(view.state)
  const lines = new Map<number, number[]>()
  const seen = new Set<number>()
  for (const { from, to } of view.visibleRanges) {
    tree.iterate({
      from,
      to,
      enter(node) {
        if (inCode.has(node.name)) return false
        if (node.name !== 'Image') return
        if (seen.has(node.from)) return false
        seen.add(node.from)
        const line = view.state.doc.lineAt(node.from)
        let positions = lines.get(line.from)
        if (!positions) {
          positions = imageLinePositions(view.state, node.from)
          lines.set(line.from, positions)
        }
        const ordinal = positions.indexOf(node.from)
        if (ordinal < 0) return false
        const source = view.state.doc.sliceString(node.from, node.to)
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
              ? new ImageWidget(src, alt, width, height, source, ordinal, open)
              : new RemoteWidget(
                  noteId!,
                  remote!,
                  alt,
                  width,
                  height,
                  source,
                  ordinal,
                  open,
                ),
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
