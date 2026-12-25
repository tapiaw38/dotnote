import { storeToRefs } from 'pinia'
import { libraryService } from '../services/library/libraryService'
import { useLibraryStore } from '../stores/libraryStore'
import { useNoteListStore } from '../stores/noteListStore'
import { useNoteSaveStore } from '../stores/noteSaveStore'
import { useUiStore } from '../stores/uiStore'
import type { Note, SaveHandlers } from '../types/library'
import { useNoteScope } from './useNoteScope'
import { useNotices } from './useNotices'

export function useNoteSave() {
  const library = useLibraryStore(libraryService)()
  const list = useNoteListStore(libraryService)()
  const save = useNoteSaveStore(libraryService)()
  const { refreshVisible } = useNoteScope()
  const { fail } = useNotices()
  const ui = useUiStore()
  const { status: saveStatus } = storeToRefs(save)

  function applyServerNote(server: Note, keepText = false) {
    const replaced = library.adopt(server, keepText || save.hasBase(server.id))
    if (replaced && server.id === list.noteId) ui.requestEditorReload()
  }

  const handlers: SaveHandlers = {
    saved: applyServerNote,
    conflicted(id, { note, copy }) {
      save.moveEdits(id, copy)
      library.prepend(copy)
      const open = list.noteId === id
      applyServerNote(note)
      if (open) list.noteId = copy.id
      ui.warn(
        `This note also changed outside the editor. Your text is in “${copy.title}”; “${note.title || 'Untitled note'}” keeps the other change.`,
      )
    },
    settled: refreshVisible,
    failed: fail,
  }

  const flushSave = () => save.flush(handlers)

  function editText(id: string, field: 'title' | 'body', value: string) {
    const note = library.findNote(id)
    if (!note || note[field] === value) return
    save.queue(id, note, { [field]: value }, handlers)
    library.editText(id, { [field]: value })
  }

  return {
    saveStatus,
    flushSave,
    applyServerNote,
    editTitle: (id: string, title: string) => editText(id, 'title', title),
    editBody: (id: string, body: string) => editText(id, 'body', body),
  }
}
