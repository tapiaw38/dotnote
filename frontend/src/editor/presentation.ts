import { syntaxTree } from '@codemirror/language'
import type { Range } from '@codemirror/state'
import { Decoration, ViewPlugin } from '@codemirror/view'
import type { DecorationSet, EditorView, ViewUpdate } from '@codemirror/view'

const inlineCode = Decoration.mark({ class: 'dn-md-inline-code' })
const linkPunctuation = Decoration.mark({ class: 'dn-md-link-mark' })
const formattingMark = Decoration.mark({ class: 'dn-md-format-mark' })
const headingMark = Decoration.mark({ class: 'dn-md-heading-mark' })
const doneTask = Decoration.mark({ class: 'dn-md-task-done' })

const formattingNodes = ['CodeMark', 'EmphasisMark', 'QuoteMark']
const taskMarker = /^(?:[-+*]|\d{1,9}[.)])[ \t]+\[[xX]\][ \t]+/

function markdownPresentation(view: EditorView): DecorationSet {
  const lines = new Map<number, Set<string>>()
  const runs: Range<Decoration>[] = []
  const tree = syntaxTree(view.state)
  const doc = view.state.doc

  function lineClass(from: number, className: string) {
    const classes = lines.get(from) ?? new Set<string>()
    classes.add(className)
    lines.set(from, classes)
  }

  for (const { from, to } of view.visibleRanges) {
    tree.iterate({
      from,
      to,
      enter(node) {
        const level = /^(?:ATX|Setext)Heading([1-6])$/.exec(node.name)?.[1]
        if (level) lineClass(doc.lineAt(node.from).from, `dn-md-h${level}`)
        if (['Blockquote', 'FencedCode', 'CodeBlock'].includes(node.name)) {
          const isQuote = node.name === 'Blockquote'
          const first = doc.lineAt(node.from).number
          const last = doc.lineAt(Math.max(node.from, node.to - 1)).number
          const start = Math.max(first, doc.lineAt(from).number)
          const end = Math.min(last, doc.lineAt(to).number)
          for (let number = start; number <= end; number++) {
            const line = doc.line(number).from
            lineClass(line, isQuote ? 'dn-md-quote' : 'dn-md-code-block')
            if (!isQuote && number === first)
              lineClass(line, 'dn-md-code-first')
            if (!isQuote && number === last) lineClass(line, 'dn-md-code-last')
          }
        }
        if (node.name === 'ListItem') {
          const line = doc.lineAt(node.from)
          const marker = taskMarker.exec(doc.sliceString(node.from, line.to))
          if (marker) {
            const start = Math.max(from, node.from + marker[0].length)
            const end = Math.min(to, line.to)
            if (end > start) runs.push(doneTask.range(start, end))
          }
        }
        const decoration =
          node.name === 'InlineCode'
            ? inlineCode
            : node.name === 'HeaderMark'
              ? headingMark
              : node.name === 'LinkMark'
                ? linkPunctuation
                : formattingNodes.includes(node.name)
                  ? formattingMark
                  : null
        if (decoration) {
          const start = Math.max(from, node.from)
          const end = Math.min(to, node.to)
          if (end > start) runs.push(decoration.range(start, end))
        }
      },
    })
  }
  for (const [start, classes] of lines) {
    runs.push(Decoration.line({ class: [...classes].join(' ') }).range(start))
  }
  return Decoration.set(runs, true)
}

export const mdPresentation = ViewPlugin.fromClass(
  class {
    decorations: DecorationSet

    constructor(view: EditorView) {
      this.decorations = markdownPresentation(view)
    }

    update(update: ViewUpdate) {
      if (
        update.docChanged ||
        update.viewportChanged ||
        syntaxTree(update.startState) !== syntaxTree(update.state)
      ) {
        this.decorations = markdownPresentation(update.view)
      }
    }
  },
  { decorations: (plugin) => plugin.decorations },
)
