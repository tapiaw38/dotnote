import { StateEffect, StateField, type EditorState } from '@codemirror/state'
import {
  Decoration,
  EditorView,
  ViewPlugin,
  WidgetType,
  type DecorationSet,
  type ViewUpdate,
} from '@codemirror/view'
import { changeHunks } from './changeHunks'
import { diffLines } from './lineDiff'
import type { MarkPhase, TrackedHunk } from './editor.types'

const fadeAfter = 3000
const removeAfter = 4000
const clearAfter = 9000
const maxShownRemovals = 20

const show = StateEffect.define<TrackedHunk[]>()
const advance = StateEffect.define<{ ids: number[]; phase: MarkPhase }>()

const phaseClass = (name: string, phase: MarkPhase) =>
  phase === 'fading' || phase === 'faded' ? `${name} cm-agent-fading` : name

class RemovedLines extends WidgetType {
  constructor(
    private readonly lines: string[],
    private readonly phase: MarkPhase,
  ) {
    super()
  }

  eq(other: RemovedLines) {
    return (
      other.phase === this.phase &&
      other.lines.join('\n') === this.lines.join('\n')
    )
  }

  toDOM() {
    const block = document.createElement('div')
    block.className = phaseClass('cm-agent-removed', this.phase)
    block.setAttribute('aria-label', 'Removed by the agent')
    const count = this.lines.length
    const shown =
      count > maxShownRemovals ? [`${count} lines removed`] : this.lines
    for (const text of shown) {
      const line = block.appendChild(document.createElement('div'))
      line.className = 'cm-agent-removed-line'
      line.textContent = text || ' '
    }
    return block
  }

  updateDOM(block: HTMLElement) {
    block.className = phaseClass('cm-agent-removed', this.phase)
    return true
  }
}

function track(state: EditorState, previous: string): TrackedHunk[] {
  const lastLine = state.doc.lines
  const changes = diffLines(previous, state.doc.toString())
  return changeHunks(changes).map((hunk, id) => {
    const past = hunk.at >= lastLine
    return {
      id,
      phase: 'unseen',
      position: past ? state.doc.length : state.doc.line(hunk.at + 1).from,
      added: hunk.added.map((index) => state.doc.line(index + 1).from),
      removed: hunk.removed.map((block) => ({
        position:
          block.at >= lastLine
            ? state.doc.length
            : state.doc.line(block.at + 1).from,
        side: block.at >= lastLine ? 1 : -1,
        lines: block.lines,
      })),
    }
  })
}

function decorate(hunks: TrackedHunk[]) {
  return Decoration.set(
    hunks.flatMap((hunk) => [
      ...(hunk.phase === 'faded'
        ? []
        : hunk.removed.map((block) =>
            Decoration.widget({
              widget: new RemovedLines(block.lines, hunk.phase),
              block: true,
              side: block.side,
            }).range(block.position),
          )),
      ...hunk.added.map((position) =>
        Decoration.line({
          class: phaseClass('cm-agent-added', hunk.phase),
        }).range(position),
      ),
    ]),
    true,
  )
}

const marks = StateField.define<{
  hunks: TrackedHunk[]
  decorations: DecorationSet
}>({
  create: () => ({ hunks: [], decorations: Decoration.none }),
  update(value, tr) {
    let hunks = value.hunks
    if (tr.docChanged && hunks.length)
      hunks = hunks.map((hunk) => ({
        ...hunk,
        position: tr.changes.mapPos(hunk.position),
        added: hunk.added.map((position) => tr.changes.mapPos(position)),
        removed: hunk.removed.map((block) => ({
          ...block,
          position: tr.changes.mapPos(block.position),
        })),
      }))
    for (const effect of tr.effects) {
      if (effect.is(show)) hunks = effect.value
      if (effect.is(advance))
        hunks = hunks
          .map((hunk) =>
            effect.value.ids.includes(hunk.id)
              ? { ...hunk, phase: effect.value.phase }
              : hunk,
          )
          .filter((hunk) => hunk.phase !== 'gone')
    }
    if (hunks === value.hunks) return value
    const starts = hunks.map((hunk) => ({
      ...hunk,
      added: hunk.added.map((position) => tr.state.doc.lineAt(position).from),
    }))
    return { hunks, decorations: decorate(starts) }
  },
  provide: (field) =>
    EditorView.decorations.from(field, (value) => value.decorations),
})

const unseen = (state: EditorState) =>
  state.field(marks).hunks.filter((hunk) => hunk.phase === 'unseen')

const tracker = ViewPlugin.fromClass(
  class {
    baseline = ''
    private readonly jump = document.createElement('button')
    private timers: ReturnType<typeof setTimeout>[] = []
    private readonly check = () => this.measure()

    constructor(private readonly view: EditorView) {
      this.jump.type = 'button'
      this.jump.className = 'cm-agent-jump'
      this.jump.hidden = true
      this.jump.addEventListener('mousedown', (event) => event.preventDefault())
      this.jump.addEventListener('click', () => this.scrollToNext())
      view.dom.appendChild(this.jump)
      view.scrollDOM.addEventListener('scroll', this.check, { passive: true })
    }

    update(update: ViewUpdate) {
      if (
        update.geometryChanged ||
        update.viewportChanged ||
        update.startState.field(marks) !== update.state.field(marks)
      )
        this.measure()
    }

    reset() {
      this.timers.forEach(clearTimeout)
      this.timers = []
    }

    scrollToNext() {
      const pending = unseen(this.view.state)
      const top = this.view.scrollDOM.scrollTop
      const next =
        pending.find(
          (hunk) => this.view.lineBlockAt(hunk.position).top > top,
        ) ?? pending[0]
      if (next)
        this.view.dispatch({
          effects: EditorView.scrollIntoView(next.position, { y: 'center' }),
        })
    }

    measure() {
      this.view.requestMeasure({
        key: this,
        read: (view) => {
          const { scrollTop, clientHeight } = view.scrollDOM
          const bottom = scrollTop + clientHeight
          const pending = unseen(view.state).map((hunk) => {
            const block = view.lineBlockAt(hunk.position)
            const top = block.top + view.documentPadding.top
            return {
              id: hunk.id,
              above: top + block.height <= scrollTop,
              seen:
                clientHeight > 0 &&
                top < bottom &&
                top + block.height > scrollTop,
            }
          })
          return pending
        },
        write: (pending) => queueMicrotask(() => this.apply(pending)),
      })
    }

    apply(pending: { id: number; above: boolean; seen: boolean }[]) {
      if (!this.view.dom.isConnected) return
      const waiting = new Set(unseen(this.view.state).map((hunk) => hunk.id))
      const seen = pending
        .filter((hunk) => hunk.seen && waiting.has(hunk.id))
        .map((hunk) => hunk.id)
      const hidden = pending.filter(
        (hunk) => !hunk.seen && waiting.has(hunk.id),
      )
      this.jump.hidden = !hidden.length
      if (hidden.length) {
        const up = hidden.every((hunk) => hunk.above)
        const noun = hidden.length === 1 ? 'change' : 'changes'
        this.jump.textContent = `${up ? '↑' : '↓'} ${hidden.length} agent ${noun}`
      }
      if (seen.length) this.start(seen)
    }

    start(ids: number[]) {
      const move = (phase: MarkPhase, delay: number) =>
        this.timers.push(
          setTimeout(
            () => this.view.dispatch({ effects: advance.of({ ids, phase }) }),
            delay,
          ),
        )
      this.view.dispatch({ effects: advance.of({ ids, phase: 'seen' }) })
      move('fading', fadeAfter)
      move('faded', removeAfter)
      move('gone', clearAfter)
    }

    destroy() {
      this.reset()
      this.jump.remove()
      this.view.scrollDOM.removeEventListener('scroll', this.check)
    }
  },
)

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
