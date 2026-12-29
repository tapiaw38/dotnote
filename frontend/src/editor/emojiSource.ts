import {
  type CompletionContext,
  type CompletionSource,
} from '@codemirror/autocomplete'
import { lineBeforeCursor } from './cursorLine'

let emojiData: Record<string, string> | undefined

let emojiLoader: Promise<Record<string, string>> | undefined

async function loadEmoji() {
  if (emojiData) return emojiData
  emojiLoader ??= import('./data/emoji.json').then((module) => {
    emojiData = (module.default ?? module) as Record<string, string>
    return emojiData
  })
  return emojiLoader
}

export const emojiSource: CompletionSource = async (
  context: CompletionContext,
) => {
  const { before, head } = lineBeforeCursor(context.state)
  const match = /(?:^|[^\w:]):([a-zA-Z0-9_+-]{2,})$/.exec(before)
  if (!match) return null
  const query = match[1].toLowerCase()
  const data = await loadEmoji()
  const popular = ['rocket', 'fire', 'tada', 'heart', 'smile', '+1', 'warning']
  const rank = (name: string) => {
    const at = popular.indexOf(name)
    return at < 0 ? 100 : at
  }
  const options = Object.entries(data)
    .filter(([name]) => name.toLowerCase().includes(query))
    .sort(([a], [b]) => {
      const ap = a.startsWith(query) ? 0 : 1
      const bp = b.startsWith(query) ? 0 : 1
      return ap - bp || rank(a) - rank(b) || a.localeCompare(b)
    })
    .slice(0, 40)
    .map(([name, emojiChar]) => ({
      label: `:${name}:`,
      detail: emojiChar,
      type: 'text',
      apply: emojiChar,
    }))
  if (!options.length) return null
  const from = head - query.length - 1
  return { from, to: head, options, filter: false }
}
