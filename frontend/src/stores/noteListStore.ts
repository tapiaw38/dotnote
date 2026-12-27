import { defineStore } from 'pinia'
import { ref } from 'vue'
import type { LibraryService } from '../services/library/libraryService'
import type { Collection, Note, NoteOrder } from '../types/library'

const trailLimit = 100

export const useNoteListStore = (service: Pick<LibraryService, 'search'>) =>
  defineStore('noteList', () => {
    const visibleIds = ref<string[]>([])
    const notebookId = ref<string | null>(null)
    const workspaceId = ref<string | null>(null)
    const tag = ref('')
    const status = ref('')
    const pinnedOnly = ref(false)
    const unreadOnly = ref(false)
    const collection = ref<Collection>(null)
    const collectionId = ref<string | null>(null)
    const noteId = ref<string | null>(null)
    const selection = ref<string[]>([])
    const selectionAnchor = ref<string | null>(null)
    const bulkUndo = ref<{ label: string; notes: Note[] } | null>(null)
    const search = ref('')
    const collapsed = ref<string[]>([])
    const trail = ref<string[]>([])
    const trailIndex = ref(-1)
    const followingTrail = ref(false)
    let searchVersion = 0

    async function query(order: NoteOrder) {
      const version = ++searchVersion
      if (collection.value) return true
      const text = unreadOnly.value
        ? [search.value, 'is:unread'].filter(Boolean).join(' ')
        : search.value
      try {
        const ids = await service.search({
          notebookId: notebookId.value ?? workspaceId.value,
          search: text,
          tag: tag.value,
          status: status.value,
          pinnedOnly: pinnedOnly.value,
          order,
        })
        if (version !== searchVersion) return false
        visibleIds.value = ids
        return true
      } catch (error) {
        if (version === searchVersion) throw error
        return false
      }
    }

    function resetScope() {
      collection.value = null
      pinnedOnly.value = false
      unreadOnly.value = false
      notebookId.value = null
      tag.value = ''
      status.value = ''
      search.value = ''
    }

    function clearSelection() {
      selection.value = []
      selectionAnchor.value = null
    }

    function toggleCollapsed(id: string) {
      collapsed.value = collapsed.value.includes(id)
        ? collapsed.value.filter((value) => value !== id)
        : [...collapsed.value, id]
    }

    function expand(ids: Set<string> | string | null) {
      const removed =
        typeof ids === 'string' ? new Set([ids]) : (ids ?? new Set<string>())
      collapsed.value = collapsed.value.filter((item) => !removed.has(item))
    }

    function extendSelection(id: string, ordered: string[]) {
      const from = ordered.indexOf(selectionAnchor.value ?? '')
      const to = ordered.indexOf(id)
      if (from < 0 || to < 0) return false
      selection.value = ordered.slice(
        Math.min(from, to),
        Math.max(from, to) + 1,
      )
      noteId.value = id
      return true
    }

    function toggleSelected(id: string) {
      if (selection.value.length === 0) {
        selection.value = noteId.value ? [noteId.value] : []
        selectionAnchor.value = noteId.value
      }
      selection.value = selection.value.includes(id)
        ? selection.value.filter((item) => item !== id)
        : [...selection.value, id]
      selectionAnchor.value = id
      if (selection.value.length === 0) {
        selectionAnchor.value = null
        return false
      }
      if (selection.value.length === 1) noteId.value = selection.value[0]
      else if (selection.value.includes(id)) noteId.value = id
      else if (!selection.value.includes(noteId.value ?? ''))
        noteId.value = selection.value[selection.value.length - 1]
      return true
    }

    function selectAll(ids: string[]) {
      if (!ids.length) return
      selection.value = ids
      selectionAnchor.value = ids[0]
    }

    function visit(id: string) {
      if (followingTrail.value || trail.value[trailIndex.value] === id) return
      trail.value.splice(trailIndex.value + 1)
      trail.value.push(id)
      if (trail.value.length > trailLimit) trail.value.shift()
      trailIndex.value = trail.value.length - 1
    }

    return {
      visibleIds,
      notebookId,
      workspaceId,
      tag,
      status,
      pinnedOnly,
      unreadOnly,
      collection,
      collectionId,
      noteId,
      selection,
      selectionAnchor,
      bulkUndo,
      search,
      collapsed,
      trail,
      trailIndex,
      followingTrail,
      query,
      resetScope,
      clearSelection,
      toggleCollapsed,
      expand,
      extendSelection,
      toggleSelected,
      selectAll,
      visit,
    }
  })
