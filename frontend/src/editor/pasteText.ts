import { type EditorState } from '@codemirror/state'
import type { CodeSnippet } from '../types/webpage'
import { fileLanguage } from './fenceLanguage'

const containerPrefix =
  /^(?:[ \t]*>[ \t]?|[ \t]*(?:[-+*]|\d{1,9}[.)])[ \t]+(?:\[[ xX]\][ \t]+)?|[ \t]+)*/

export function titleLink(title: string, url: string) {
  const label = title.replace(/[\\`*_[\]<>~$&|]/g, '\\$&')
  const destination = /[()]/.test(url) ? `<${url}>` : url
  return `[${label}](${destination})`
}

export function snippetBlock(
  state: EditorState,
  { from, to, url }: { from: number; to: number; url: string },
  { code, fence, filename, firstLine }: CodeSnippet,
) {
  const line = state.doc.lineAt(from)
  const prefix = containerPrefix.exec(line.text)![0]
  const indent = prefix
    .replace(/\[[ xX]\][ \t]+/g, '')
    .replace(/[-+*]|\d{1,9}[.)]/g, (mark) => ' '.repeat(mark.length))
  const startsLine = from - line.from <= prefix.length
  const name = filename.replace(/\\+$/, '').replace(/"/g, '\\"')
  const block = [
    `${fence}${fileLanguage(filename)} filename="${name}" line=${firstLine}`,
    ...code.split('\n'),
    fence,
    url,
  ].join(`\n${indent}`)
  const lead = startsLine ? '' : `\n${indent}`
  const rest = state.sliceDoc(to, line.to)
  const trail = rest.trim() ? `\n${indent}` : ''
  return lead + block + trail
}
