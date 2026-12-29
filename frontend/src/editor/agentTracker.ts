import { EditorView, ViewPlugin, type ViewUpdate } from '@codemirror/view'
import type { MarkPhase } from './editor.types'
import { unseen, marks, advance } from './agentMarks'

const fadeAfter = 3000

const removeAfter = 4000

const clearAfter = 9000

type HunkVisibility = { id: number; above: boolean; seen: boolean }

function hunkVisibility(view: EditorView): HunkVisibility[] {
  const { scrollTop, clientHeight } = view.scrollDOM
  const bottom = scrollTop + clientHeight
  return unseen(view.state).map((hunk) => {
    const block = view.lineBlockAt(hunk.position)
    const top = block.top + view.documentPadding.top
    return {
      id: hunk.id,
      above: top + block.height <= scrollTop,
      seen: clientHeight > 0 && top < bottom && top + block.height > scrollTop,
    }
  })
}

function jumpButton(view: EditorView, jump: () => void) {
  const button = document.createElement('button')
  button.type = 'button'
  button.className = 'cm-agent-jump'
  button.hidden = true
  button.addEventListener('mousedown', (event) => event.preventDefault())
  button.addEventListener('click', jump)
  view.dom.appendChild(button)
  return button
}

function announceHidden(button: HTMLButtonElement, hidden: HunkVisibility[]) {
  button.hidden = !hidden.length
  if (!hidden.length) return
  const up = hidden.every((hunk) => hunk.above)
  const noun = hidden.length === 1 ? 'change' : 'changes'
  button.textContent = `${up ? '↑' : '↓'} ${hidden.length} agent ${noun}`
}

export const tracker = ViewPlugin.fromClass(
  class {
    baseline = ''
    private readonly jump: HTMLButtonElement
    private timers: ReturnType<typeof setTimeout>[] = []
    private readonly check = () => this.measure()

    constructor(private readonly view: EditorView) {
      this.jump = jumpButton(view, () => this.scrollToNext())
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
        read: hunkVisibility,
        write: (pending) => queueMicrotask(() => this.apply(pending)),
      })
    }

    apply(pending: HunkVisibility[]) {
      if (!this.view.dom.isConnected) return
      const waiting = new Set(unseen(this.view.state).map((hunk) => hunk.id))
      const seen = pending
        .filter((hunk) => hunk.seen && waiting.has(hunk.id))
        .map((hunk) => hunk.id)
      announceHidden(
        this.jump,
        pending.filter((hunk) => !hunk.seen && waiting.has(hunk.id)),
      )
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
