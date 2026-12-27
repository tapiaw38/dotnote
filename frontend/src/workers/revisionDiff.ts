import type {
  RevisionDiffRequest,
  RevisionDiffResult,
  TextDiffSection,
} from '../types/diff'
import { textDiff } from '../utils/textDiff'

const pageSize = 8192
const pageBlocks = 200
const preciseLimit = 1024 * 1024

function sliceEnd(text: string, start: number, max: number) {
  let end = Math.min(start + max, text.length)
  const last = text.charCodeAt(end - 1)
  if (end < text.length && last >= 0xd800 && last <= 0xdbff) end--
  return end
}

function fullTextPages(text: string) {
  const pages: string[] = []
  for (let start = 0; start < text.length;) {
    const end = sliceEnd(text, start, pageSize)
    pages.push(text.slice(start, end))
    start = end
  }
  return pages.length ? pages : ['']
}

function paginate(sections: TextDiffSection[]) {
  const pages: TextDiffSection[][] = []
  let page: TextDiffSection[] = []
  let size = 0
  let blocks = 0

  function nextPage() {
    if (page.length) pages.push(page)
    page = []
    size = 0
    blocks = 0
  }

  for (const section of sections) {
    let line = section.line
    let part: TextDiffSection | undefined
    for (const block of section.blocks) {
      for (let start = 0; start < block.text.length;) {
        if (size >= pageSize - 1 || blocks >= pageBlocks) {
          nextPage()
          part = undefined
        }
        if (!part) {
          part = { line, blocks: [] }
          page.push(part)
        }
        const end = sliceEnd(block.text, start, pageSize - size)
        const text = block.text.slice(start, end)
        part.blocks.push({ kind: block.kind, text })
        if (block.kind !== 'removed') line += text.split('\n').length - 1
        size += text.length
        blocks++
        start = end
      }
    }
  }
  nextPage()
  return pages
}

function hasLargeSharedEdges(before: string, after: string) {
  const limit = Math.min(before.length, after.length)
  let start = 0
  while (start < limit && before.charCodeAt(start) === after.charCodeAt(start))
    start++
  let end = 0
  while (
    end < limit - start &&
    before.charCodeAt(before.length - 1 - end) ===
      after.charCodeAt(after.length - 1 - end)
  )
    end++
  return start + end >= limit / 2
}

function compare(input: RevisionDiffRequest): RevisionDiffResult {
  const { beforeTitle, afterTitle, beforeBody, afterBody } = input
  const coarse =
    beforeBody !== afterBody &&
    beforeBody.length + afterBody.length > preciseLimit &&
    !hasLargeSharedEdges(beforeBody, afterBody)
  const sections =
    beforeBody === afterBody
      ? []
      : coarse
        ? [
            {
              line: 1,
              blocks: [
                ...textDiff(beforeBody, '').flatMap(
                  (section) => section.blocks,
                ),
                ...textDiff('', afterBody).flatMap((section) => section.blocks),
              ],
            },
          ]
        : textDiff(beforeBody, afterBody)
  return {
    title: textDiff(beforeTitle, afterTitle),
    pages: paginate(sections),
    fullPages: fullTextPages(beforeBody),
    coarse,
  }
}

self.addEventListener('message', (event: MessageEvent<RevisionDiffRequest>) => {
  const scope = self as unknown as {
    postMessage: (result: RevisionDiffResult) => void
  }
  scope.postMessage(compare(event.data))
})
