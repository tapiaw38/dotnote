import {
  pickedCompletion,
  type Completion,
  type CompletionContext,
  type CompletionResult,
} from '@codemirror/autocomplete'
import { isolateHistory } from '@codemirror/commands'
import { ensureSyntaxTree } from '@codemirror/language'
import { languages } from '@codemirror/language-data'
import type { EditorState } from '@codemirror/state'
import type { EditorView } from '@codemirror/view'
import type { SyntaxNode } from '@lezer/common'
import { fenceIdentifier } from './fenceLanguage'

const openingLine =
  /^((?:[ \t>]|[-+*][ \t]|\d{1,9}[.)][ \t])*)(`{3,}|~{3,})([\w+#.-]*)$/
const fenceLine = /^(?:[ \t>]|[-+*][ \t]|\d{1,9}[.)][ \t])*(`{3,}|~{3,})(.*)$/
const parseBudget = 100

const popular = [
  'javascript',
  'typescript',
  'python',
  'go',
  'shell',
  'json',
  'yaml',
  'sql',
  'html',
  'css',
  'rust',
  'java',
]

function opensBlock(state: EditorState, fenceAt: number) {
  let node: SyntaxNode | null =
    ensureSyntaxTree(state, fenceAt + 3, parseBudget)?.resolveInner(
      fenceAt,
      1,
    ) ?? null
  while (node && node.name !== 'FencedCode') node = node.parent
  return node?.from === fenceAt
}

function alreadyClosed(state: EditorState, line: number, fence: string) {
  let open = ''
  for (let number = line + 1; number <= state.doc.lines; number++) {
    const match = fenceLine.exec(state.doc.line(number).text)
    if (!match) continue
    const [, marker, info] = match
    if (!open) open = marker!
    else if (marker!.startsWith(open) && !info!.trim()) open = ''
  }
  return open !== '' && open[0] === fence[0] && open.length >= fence.length
}

function insertFence(
  identifier: string,
  prefix: string,
  fence: string,
  view: EditorView,
  completion: Completion,
  from: number,
  to: number,
) {
  const { doc } = view.state
  const line = doc.lineAt(from)
  const indent = prefix.replace(/[-+*]|\d{1,9}[.)]/g, (mark) =>
    ' '.repeat(mark.length),
  )
  let insert = identifier
  let cursor = from + identifier.length
  if (!alreadyClosed(view.state, line.number, fence)) {
    insert += `\n${indent}\n${indent}${fence}`
    cursor += 1 + indent.length
  } else {
    const next = line.number < doc.lines ? doc.line(line.number + 1) : undefined
    if (next && !fenceLine.test(next.text))
      cursor += 1 + Math.min(indent.length, next.length)
    else {
      insert += `\n${indent}`
      cursor += 1 + indent.length
    }
  }
  view.dispatch({
    changes: { from, to, insert },
    selection: { anchor: cursor },
    annotations: [pickedCompletion.of(completion), isolateHistory.of('full')],
    scrollIntoView: true,
    userEvent: 'input.complete',
  })
}

function rank(identifier: string, names: string[], query: string) {
  if (query && names.includes(query)) return 0
  const known = popular.indexOf(identifier)
  const starts = names.some((name) => name.startsWith(query)) ? 100 : 200
  return starts + (known < 0 ? popular.length : known)
}

export function fenceLanguages(
  context: CompletionContext,
): CompletionResult | null {
  const { state } = context
  const { main, ranges } = state.selection
  if (ranges.length !== 1 || !main.empty) return null
  const line = state.doc.lineAt(main.head)
  if (main.head !== line.to) return null
  const match = openingLine.exec(line.text)
  if (!match) return null
  const [, prefix = '', fence = '', typed = ''] = match
  if (!opensBlock(state, line.from + prefix.length)) return null
  const query = typed.toLowerCase()

  const option = (label: string, identifier: string): Completion => ({
    label,
    detail: identifier,
    type: 'keyword',
    apply: (view, completion, from, to) =>
      insertFence(identifier, prefix, fence, view, completion, from, to),
  })

  const options = languages
    .map((language) => {
      const names = [language.name.toLowerCase(), ...language.alias]
      return {
        language,
        names,
        identifier: fenceIdentifier(language, query),
      }
    })
    .filter(
      ({ names, identifier }) =>
        identifier && names.some((name) => name.includes(query)),
    )
    .sort(
      (a, b) =>
        rank(a.identifier, a.names, query) -
          rank(b.identifier, b.names, query) ||
        a.language.name.localeCompare(b.language.name),
    )
    .map(({ language, identifier }) => option(language.name, identifier))
  if (!query) options.unshift(option('Plain text', ''))
  if (!options.length) return null
  return {
    from: line.from + prefix.length + fence.length,
    options,
    filter: false,
  }
}
