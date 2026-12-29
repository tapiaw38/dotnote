import { ensureSyntaxTree } from '@codemirror/language'
import {
  StateEffect,
  StateField,
  type EditorState,
  type Transaction,
} from '@codemirror/state'

const singleURL = /^https?:\/\/[^\s<>"`]+$/i

const literalContexts = /Code|Link|Image|Comment|HTML/

const precededByMarkup = /[(<"'![]$/

const parseBudget = 100

export type Pasted = { from: number; to: number; url: string; after: string }

export type Offer = Pasted & { id: object }

export const closeOffer = StateEffect.define<null>()

export const startRequest = StateEffect.define<{
  key: symbol
  pasted: Pasted
}>()

export const endRequest = StateEffect.define<symbol>()

function inLiteralContext(state: EditorState, from: number, to: number) {
  const tree = ensureSyntaxTree(state, to, parseBudget)
  for (let node = tree?.resolveInner(from, 1) ?? null; node; node = node.parent)
    if (literalContexts.test(node.name)) return true
  return false
}

export function pastedURL(transaction: Transaction): Pasted | null {
  const { selection } = transaction.startState
  if (!transaction.isUserEvent('input.paste') || !transaction.docChanged)
    return null
  if (selection.ranges.length !== 1 || !selection.main.empty) return null
  const inserted: Pasted[] = []
  transaction.changes.iterChanges((_fromA, _toA, from, to, text) => {
    inserted.push({ from, to, url: text.toString(), after: '' })
  })
  const [change] = inserted
  if (inserted.length !== 1 || !change || !singleURL.test(change.url))
    return null
  const { state } = transaction
  const line = state.doc.lineAt(change.from)
  const before = line.text.slice(0, change.from - line.from)
  if (precededByMarkup.test(before)) return null
  if (inLiteralContext(state, change.from, change.to)) return null
  return { ...change, after: state.sliceDoc(change.to, change.to + 1) }
}

export function mapped(pasted: Pasted, transaction: Transaction): Pasted {
  return {
    ...pasted,
    from: transaction.changes.mapPos(pasted.from, 1),
    to: Math.max(
      transaction.changes.mapPos(pasted.from, 1),
      transaction.changes.mapPos(pasted.to, -1),
    ),
  }
}

export const requests = StateField.define<ReadonlyMap<symbol, Pasted>>({
  create: () => new Map(),
  update(value, transaction) {
    let next = value
    if (transaction.docChanged && value.size)
      next = new Map(
        [...value].map(([key, pasted]) => [key, mapped(pasted, transaction)]),
      )
    for (const effect of transaction.effects) {
      if (effect.is(startRequest))
        next = new Map(next).set(effect.value.key, effect.value.pasted)
      if (effect.is(endRequest)) {
        const remaining = new Map(next)
        remaining.delete(effect.value)
        next = remaining
      }
    }
    return next
  },
})

export function unchanged(
  state: EditorState,
  { from, to, url, after }: Pasted,
) {
  const next = state.sliceDoc(to, to + 1)
  return (
    state.sliceDoc(from, to) === url &&
    (!next || /\s/.test(next) || next === after)
  )
}
