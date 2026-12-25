import { lineOf, parseScript, scriptBlocks, sfc, sourceFiles, ts } from './frontend-sources.mjs'

const allowed = [/^\/\/\/\s*<reference\s/, /Code generated .* DO NOT EDIT/, /@license|@preserve|SPDX-License-Identifier|Copyright/]

function scriptComments(content) {
  const source = parseScript(content)
  const ranges = new Map()
  const add = (found) => found?.forEach((range) => ranges.set(range.pos, range.end))
  const visit = (node) => {
    if (node.kind === ts.SyntaxKind.JSDoc) return
    if (node.kind !== ts.SyntaxKind.JsxText) {
      add(ts.getLeadingCommentRanges(content, node.pos))
      add(ts.getTrailingCommentRanges(content, node.end))
    }
    node.getChildren(source).forEach(visit)
  }
  visit(source)
  return [...ranges].map(([pos, end]) => ({ offset: pos, text: content.slice(pos, end) }))
}

function styleComments(content) {
  const found = []
  const token = /"(?:\\.|[^"\\\n])*"|'(?:\\.|[^'\\\n])*'|url\([^)"']*\)|\/\*[\s\S]*?\*\//g
  for (const match of content.matchAll(token)) {
    if (match[0].startsWith('/*')) found.push({ offset: match.index, text: match[0] })
  }
  return found
}

function commentsOf(file) {
  if (file.name.endsWith('.css')) return styleComments(file.text)
  const shift = (offset) => (comment) => ({ ...comment, offset: comment.offset + offset })
  const found = scriptBlocks(file).flatMap((block) => scriptComments(block.content).map(shift(block.offset)))
  if (!file.name.endsWith('.vue')) return found
  const { descriptor } = sfc.parse(file.text)
  for (const style of descriptor.styles) {
    found.push(...styleComments(style.content).map(shift(style.loc.start.offset)))
  }
  if (descriptor.template) {
    const open = file.text.indexOf('<template')
    const close = file.text.lastIndexOf('</template>')
    for (const match of file.text.slice(open, close).matchAll(/<!--[\s\S]*?-->/g)) {
      found.push({ offset: open + match.index, text: match[0] })
    }
  }
  return found
}

const report = process.argv.includes('--report')
let lines = 0
for (const file of sourceFiles()) {
  for (const comment of commentsOf(file).sort((a, b) => a.offset - b.offset)) {
    if (allowed.some((pattern) => pattern.test(comment.text))) continue
    lines += comment.text.split('\n').length
    console.log(`${file.label}:${lineOf(file.text, comment.offset)}: ${comment.text.split('\n')[0]}`)
  }
}
console.log(`frontend comment lines: ${lines}`)
if (lines && !report) process.exit(1)
