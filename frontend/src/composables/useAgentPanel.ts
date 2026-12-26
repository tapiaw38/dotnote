import { onBeforeUnmount, reactive } from 'vue'
import { useModalStore } from '../stores/modalStore'

import { useAgent } from './useAgent'
import { useLibrary } from './useLibrary'
import { useNoteList } from './useNoteList'

const keyStep = 16

export function useAgentPanel() {
  const agent = reactive(useAgent())
  const { openNote: openListNote, showCollection } = useNoteList()
  const { trashedNotes } = useLibrary()
  const modal = useModalStore()
  let drag: { id: number; y: number; height: number } | undefined

  function startResize(event: PointerEvent) {
    if (event.button !== 0) return
    const target = event.currentTarget as HTMLElement
    const sessions = target.parentElement?.querySelector('.agent-sessions')
    drag = {
      id: event.pointerId,
      y: event.clientY,
      height: sessions?.getBoundingClientRect().height ?? agent.panel.height,
    }
    target.setPointerCapture(event.pointerId)
    event.preventDefault()
  }

  function moveResize(event: PointerEvent) {
    if (drag?.id === event.pointerId)
      agent.resize(drag.height + drag.y - event.clientY)
  }

  function endResize(event: PointerEvent) {
    if (drag?.id === event.pointerId) drag = undefined
  }

  function keyResize(event: KeyboardEvent) {
    const step = { ArrowUp: keyStep, ArrowDown: -keyStep }[event.key]
    if (!step) return
    event.preventDefault()
    agent.resize(agent.panel.height + step)
  }

  function openNote(id: string) {
    if (trashedNotes.value.some((note) => note.id === id))
      void showCollection('trash')
    else void openListNote(id)
  }

  function review() {
    modal.open({ kind: 'agentProposals' })
  }

  onBeforeUnmount(() => (drag = undefined))

  return {
    agent,
    startResize,
    moveResize,
    endResize,
    keyResize,
    openNote,
    review,
  }
}
