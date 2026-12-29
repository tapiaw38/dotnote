import type { BulkOp, NoteStatus } from '../../types/library'
import type { useLibraryStore } from '../../stores/libraryStore'
import type { useNoteListStore } from '../../stores/noteListStore'
import type { useNoteList } from '../useNoteList'
import type { useUiStore } from '../../stores/uiStore'
import type { useLibrarySync } from './librarySync'

type Deps = {
  library: ReturnType<ReturnType<typeof useLibraryStore>>
  list: ReturnType<ReturnType<typeof useNoteListStore>>
  notes: ReturnType<typeof useNoteList>
  ui: ReturnType<typeof useUiStore>
  sync: ReturnType<typeof useLibrarySync>
}

export function useBulkActions(deps: Deps) {
  const { library, list, notes, ui, sync } = deps
  const { mutate } = sync

  async function performBulk(label: string, op: BulkOp) {
    const single = list.noteId ? [list.noteId] : []
    const ids = list.selection.length > 1 ? [...list.selection] : single
    if (!ids.length) return
    await mutate(async () => {
      const previous = await library.bulkUpdate(ids, op)
      list.bulkUndo = { label, notes: previous }
      await library.refresh()
      await notes.refreshVisible()
      list.selection = list.selection.filter((id) => {
        const note = library.findNote(id)
        return note && (op.kind === 'trash') === (note.deletedAt !== undefined)
      })
    })
  }

  async function undoBulk() {
    const undo = list.bulkUndo
    if (!undo) return
    await mutate(async () => {
      await library.bulkRestore(undo.notes)
      list.bulkUndo = null
      await library.refresh()
      await notes.refreshVisible()
      ui.notify('Bulk action undone.')
    })
  }

  return {
    undoBulk,
    bulkMove: (notebookId: string | null) =>
      performBulk('move', { kind: 'move', notebookId }),
    bulkAddTag: (tag: string) =>
      performBulk('add tag', { kind: 'addTag', tag }),
    bulkRemoveTag: (tag: string) =>
      performBulk('remove tag', { kind: 'removeTag', tag }),
    bulkStatus: (status: NoteStatus) =>
      performBulk('status', { kind: 'status', status }),
    bulkPin: (pinned: boolean) =>
      performBulk(pinned ? 'pin' : 'unpin', { kind: pinned ? 'pin' : 'unpin' }),
    bulkTrash: () => performBulk('trash', { kind: 'trash' }),
  }
}
