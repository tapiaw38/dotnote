import { parser, TaskList } from '@lezer/markdown'
import type { TaskProgress } from '../types/library'

const candidate = /\[[ xX]\][ \t]/
const hiddenOpener = /<!--|\$\$/
const taskText = /^\[([ xX])\](?=[ \t]+\S|[ \t]+\n)/
const containers = /^(?:[ \t]*(?:>|[-+*](?=[ \t])|\d{1,9}[.)](?=[ \t])))*[ \t]*/
const fence = /^(`{3,}(?=[^`]*$)|~{3,})/

const taskParser = parser.configure([
  TaskList,
  { remove: ['HTMLBlock', 'HTMLTag'] },
])

function indentedCode(source: string) {
  const ranges: { from: number; to: number }[] = []
  taskParser.parse(source).iterate({
    enter: ({ name, from, to }) => {
      if (name === 'CodeBlock') ranges.push({ from, to })
    },
  })
  return ranges
}

function closerEnd(
  source: string,
  from: number,
  closer: string,
  quoted: boolean,
) {
  const found = source.indexOf(closer, from)
  if (found < 0) return -1
  const crossed = source.slice(from, found).split('\n').slice(1)
  if (quoted && crossed.some((line) => !/^ {0,3}>/.test(line))) return -1
  return found + closer.length
}

function withoutHiddenBlocks(source: string) {
  if (!hiddenOpener.test(source)) return source
  const code = indentedCode(source)
  let result = ''
  let kept = 0
  let open = ''
  for (let from = 0; from < source.length;) {
    const newline = source.indexOf('\n', from)
    let to = newline < 0 ? source.length : newline
    const line = source.slice(from, to)
    const prefix = containers.exec(line)?.[0] ?? ''
    const rest = line.slice(prefix.length)
    const marks = fence.exec(rest)?.[0] ?? ''
    if (open) {
      if (marks.startsWith(open) && !rest.slice(marks.length).trim()) open = ''
    } else if (marks) {
      open = marks
    } else {
      const comment = rest.startsWith('<!--')
      const start = from + prefix.length
      const end =
        (comment || rest.startsWith('$$')) &&
        !code.some((range) => start >= range.from && start < range.to)
          ? closerEnd(
              source,
              start + 2,
              comment ? '-->' : '$$',
              prefix.includes('>'),
            )
          : -1
      if (end >= 0) {
        result += source.slice(kept, start)
        kept = end
        while (source[kept] === ' ' || source[kept] === '\t') kept++
        const closing = source.indexOf('\n', end)
        to = closing < 0 ? source.length : closing
      }
    }
    from = to + 1
  }
  return result + source.slice(kept)
}

export function taskProgress(body: string): TaskProgress | null {
  if (!candidate.test(body)) return null
  const source = withoutHiddenBlocks(body.replace(/\r\n?/g, '\n'))
  let done = 0
  let total = 0
  taskParser.parse(source).iterate({
    enter: (node) => {
      if (node.name !== 'Task' || node.node.prevSibling?.name !== 'ListMark')
        return
      const match = taskText.exec(source.slice(node.from, node.to))
      if (!match) return
      total++
      if (match[1] !== ' ') done++
    },
  })
  return total ? { done, total } : null
}
