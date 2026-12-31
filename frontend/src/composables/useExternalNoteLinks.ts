import { nextTick, reactive, watch } from 'vue'
import { noteLinkService } from '../services/noteLinks/noteLinkService'
import { useModalStore } from '../stores/modalStore'
import { useUiStore } from '../stores/uiStore'
import type { ExternalNoteLinkEvent } from '../types/noteLinks'
import { errorMessage } from '../utils/errors'
import { parseNoteLink } from '../utils/noteLinks'
import { useLibrary } from './useLibrary'
import { useNoteList } from './useNoteList'
import { useNoteNavigation } from './useNoteNavigation'
import { useNoteSave } from './useNoteSave'

export function useExternalNoteLinks() {
  const library = reactive(useLibrary())
  const list = reactive(useNoteList())
  const save = useNoteSave()
  const modal = useModalStore()
  const ui = useUiStore()
  const { revealHeading, revealLines } = useNoteNavigation()
  let pending: ExternalNoteLinkEvent | null = null
  let latest = 0
  let ready = false
  let running = false
  let disposed = false
  let stop: (() => void) | undefined
  const observer = new MutationObserver(() => void drain())

  function blocked() {
    return (
      !!modal.current ||
      modal.quickOpen ||
      !!document.querySelector('dialog[open], [role="dialog"]')
    )
  }

  function receive(event: ExternalNoteLinkEvent) {
    if (disposed || event.sequence <= latest) return
    latest = event.sequence
    pending = event
    void drain()
  }

  function hasNewer(sequence: number) {
    return pending !== null && pending.sequence > sequence
  }

  async function drain() {
    if (!ready || disposed || running || !pending || blocked()) return
    running = true
    try {
      const current = pending
      pending = null
      const target = parseNoteLink(current.link)
      if (!target) {
        ui.error = 'Invalid note link.'
        return
      }
      if (!library.activeNotes.some((note) => note.id === target.id)) {
        ui.error = 'Linked note not found or in Trash.'
        return
      }
      await save.flushSave()
      if (save.saveStatus.value === 'failed') return
      if (blocked() || hasNewer(current.sequence)) {
        pending ??= current
        return
      }
      if (list.noteId !== target.id) await list.openNote(target.id)
      await nextTick()
      if (target.lines)
        await revealLines(target.id, target.lines.from, target.lines.to)
      else if (target.anchor) await revealHeading(target.id, target.anchor)
    } catch (error) {
      ui.error = errorMessage(error)
    } finally {
      running = false
      if (pending && !blocked()) void drain()
    }
  }

  watch(
    () => [modal.current, modal.quickOpen],
    () => void nextTick().then(drain),
  )

  function listen() {
    stop = noteLinkService.onOpen(receive)
    observer.observe(document.body, {
      childList: true,
      subtree: true,
      attributes: true,
      attributeFilter: ['open', 'role'],
    })
  }

  async function markReady() {
    const initial = await noteLinkService.ready()
    if (initial) receive(initial)
    ready = true
    await drain()
  }

  function dispose() {
    disposed = true
    observer.disconnect()
    stop?.()
  }

  return { listen, markReady, dispose }
}
