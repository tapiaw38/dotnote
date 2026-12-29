import { isolateHistory } from '@codemirror/commands'
import { Annotation, Transaction } from '@codemirror/state'
import type { EditorView } from '@codemirror/view'
import type { EditorSession } from './editor.types'

const remoteAnnotation = Annotation.define<boolean>()

export function applyRemoteBody(
  view: EditorView,
  session: EditorSession,
  id: string,
  body: string,
) {
  if (session.activeId !== id || session.applyingRemote) return false
  const current = view.state.doc.toString()
  if (current === body) return true
  let prefix = 0
  const maxPrefix = Math.min(current.length, body.length)
  while (prefix < maxPrefix && current[prefix] === body[prefix]) prefix++
  if (prefix > 0 && prefix < current.length && prefix < body.length) {
    const code = current.charCodeAt(prefix - 1)
    if (code >= 0xd800 && code <= 0xdbff) prefix--
  }
  let suffix = 0
  const maxSuffix = Math.min(current.length - prefix, body.length - prefix)
  while (
    suffix < maxSuffix &&
    current[current.length - 1 - suffix] === body[body.length - 1 - suffix]
  )
    suffix++
  if (suffix > 0) {
    const code = body.charCodeAt(body.length - suffix)
    if (code >= 0xdc00 && code <= 0xdfff) suffix--
  }
  const from = prefix
  const to = current.length - suffix
  const insert = body.slice(prefix, body.length - suffix)
  session.applyingRemote = true
  try {
    view.dispatch({
      changes: { from, to, insert },
      annotations: [
        Transaction.addToHistory.of(true),
        isolateHistory.of('full'),
        remoteAnnotation.of(true),
      ],
    })
  } finally {
    session.applyingRemote = false
  }
  return true
}
