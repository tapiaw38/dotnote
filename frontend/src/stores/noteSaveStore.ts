import { defineStore } from 'pinia'
import { ref } from 'vue'
import type { LibraryService } from '../services/library/libraryService'
import type {
  Note,
  NoteText,
  PendingSave,
  SaveHandlers,
  SaveStatus,
} from '../types/library'

const saveDelay = 400

export const useNoteSaveStore = (
  service: Pick<LibraryService, 'saveNoteEdit'>,
) =>
  defineStore('noteSave', () => {
    const status = ref<SaveStatus>('saved')
    const pending = ref<PendingSave | null>(null)
    const queued = ref<PendingSave[]>([])
    const bases = ref(new Map<string, NoteText>())
    const failed = ref(new Map<string, PendingSave>())
    const run = ref(0)
    let timer: ReturnType<typeof setTimeout> | undefined
    let chain: Promise<void> = Promise.resolve()

    const hasBase = (id: string) => bases.value.has(id)
    const hasPending = () => pending.value !== null
    const unsaved = (id: string) =>
      pending.value?.id === id || queued.value.some((job) => job.id === id)

    function queue(
      id: string,
      current: NoteText,
      patch: Partial<NoteText>,
      handlers: SaveHandlers,
    ) {
      if (!bases.value.has(id))
        bases.value.set(id, { title: current.title, body: current.body })
      if (pending.value && pending.value.id !== id) void flush(handlers)
      pending.value = { ...(pending.value ?? { id }), ...patch }
      status.value = 'saving'
      clearTimeout(timer)
      timer = setTimeout(() => void flush(handlers), saveDelay)
    }

    function flush(handlers: SaveHandlers) {
      clearTimeout(timer)
      if (!pending.value) return chain
      queued.value.push(pending.value)
      const job = queued.value[queued.value.length - 1]
      pending.value = null
      const current = ++run.value
      chain = chain.then(async () => {
        queued.value.splice(queued.value.indexOf(job), 1)
        try {
          await send(job, handlers)
          if (current === run.value) status.value = 'saved'
          await handlers.settled()
        } catch (error) {
          failed.value.set(job.id, { ...failed.value.get(job.id), ...job })
          if (current === run.value) status.value = 'failed'
          handlers.failed(error)
        }
      })
      return chain
    }

    async function send(job: PendingSave, handlers: SaveHandlers) {
      const base = bases.value.get(job.id)
      if (!base) return
      const edit = { ...base, ...failed.value.get(job.id), ...job }
      const sent = { title: edit.title, body: edit.body }
      const { note, copy } = await service.saveNoteEdit(job.id, base, sent)
      failed.value.delete(job.id)
      if (copy) return handlers.conflicted(job.id, { note, copy })
      const waiting = unsaved(job.id)
      if (waiting) bases.value.set(job.id, sent)
      else bases.value.delete(job.id)
      handlers.saved(note, waiting)
    }

    function moveEdits(from: string, copy: Note) {
      const later = [
        ...queued.value,
        ...(pending.value ? [pending.value] : []),
      ].filter((job) => job.id === from)
      const sent = { title: copy.title, body: copy.body }
      for (const job of later) {
        if (job.title !== undefined) copy.title = job.title
        if (job.body !== undefined) copy.body = job.body
        job.id = copy.id
      }
      bases.value.delete(from)
      if (later.length) bases.value.set(copy.id, sent)
    }

    return { status, run, hasBase, hasPending, queue, flush, moveEdits }
  })
