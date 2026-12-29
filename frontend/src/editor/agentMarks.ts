import { StateEffect, StateField, type EditorState } from '@codemirror/state'
import {
  Decoration,
  EditorView,
  WidgetType,
  type DecorationSet,
} from '@codemirror/view'
import { changeHunks } from './changeHunks'
import { diffLines } from './lineDiff'
import type { MarkPhase, TrackedHunk } from './editor.types'

const maxShownRemovals = 20

export const show = StateEffect.define<TrackedHunk[]>()

export const advance = StateEffect.define<{ ids: number[]; phase: MarkPhase }>()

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

export function track(state: EditorState, previous: string): TrackedHunk[] {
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

export const marks = StateField.define<{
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

export const unseen = (state: EditorState) =>
  state.field(marks).hunks.filter((hunk) => hunk.phase === 'unseen')
