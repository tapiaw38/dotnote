import { completionStatus } from '@codemirror/autocomplete'
import { isolateHistory } from '@codemirror/commands'
import { Prec } from '@codemirror/state'
import { keymap, type EditorView } from '@codemirror/view'
import { listIndex } from './listIndex'
import { listRegion } from './listRegion'
import { type Change, type Direction, plan, renumbering } from './listRenumber'
import { probe, selectedItems, prefixChanges } from './listProbe'

const inOrder = (changes: Change[]) => changes.sort((a, b) => a.from - b.from)

export function moveListItems(view: EditorView, direction: Direction) {
  const region = listRegion(view.state)
  if (!region) return false
  const probed = probe(region.state)
  const index = listIndex(probed.state)
  if (!index) return true
  const items = selectedItems(probed.state, index)
  if (!items.length) return false
  const planned = plan(probed.state, items, direction)
  if (!planned.moves.length) return true
  const shifted = probed.state.update({
    changes: inOrder(planned.changes),
  }).state
  const reread = listIndex(shifted)
  if (!reread) return true
  const renumbered = shifted.update({
    changes: inOrder(renumbering(shifted, reread, planned)),
  }).state
  const changes = view.state.changes(
    prefixChanges(region.state, renumbered, probed.filler).map((change) => ({
      insert: change.insert,
      from: change.from + region.offset,
      to: change.to + region.offset,
    })),
  )
  view.dispatch({
    changes,
    selection: view.state.selection.map(changes, 1),
    annotations: isolateHistory.of('full'),
    scrollIntoView: true,
    userEvent: 'input.indent',
  })
  return true
}

export function listKeys(typing: (view: EditorView) => boolean) {
  const move = (direction: Direction) => (view: EditorView) =>
    !view.state.readOnly &&
    typing(view) &&
    completionStatus(view.state) !== 'active' &&
    moveListItems(view, direction)
  return Prec.high(keymap.of([{ key: 'Tab', run: move(1), shift: move(-1) }]))
}
