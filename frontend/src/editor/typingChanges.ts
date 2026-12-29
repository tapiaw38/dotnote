import type { Transaction } from '@codemirror/state'

const nonTypingInputs = [
  'input.paste',
  'input.drop',
  'input.complete',
  'input.indent',
]

export function changesWritingContext(transaction: Transaction) {
  if (transaction.isUserEvent('input.type')) return true
  if (transaction.isUserEvent('delete.backward')) return true
  return (
    transaction.isUserEvent('input') &&
    !nonTypingInputs.some((event) => transaction.isUserEvent(event))
  )
}
