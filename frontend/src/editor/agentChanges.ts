import { EditorView } from '@codemirror/view'
import { marks, unseen, track, show } from './agentMarks'
import { tracker } from './agentTracker'

export const agentChanges = [marks, tracker]

export function showAgentChanges(
  view: EditorView,
  previous: string,
  jump: boolean,
) {
  const plugin = view.plugin(tracker)
  if (!plugin) return
  const baseline = unseen(view.state).length ? plugin.baseline : previous
  const hunks = track(view.state, baseline)
  plugin.reset()
  plugin.baseline = baseline
  view.dispatch({
    effects: [
      show.of(hunks),
      ...(jump && hunks.length
        ? [EditorView.scrollIntoView(hunks[0].position, { y: 'center' })]
        : []),
    ],
  })
}

export function clearAgentChanges(view: EditorView) {
  view.plugin(tracker)?.reset()
  view.dispatch({ effects: show.of([]) })
}

export function unseenBaseline(view: EditorView) {
  const plugin = view.plugin(tracker)
  return plugin && unseen(view.state).length ? plugin.baseline : null
}
