import { computed } from 'vue'
import { statusCountsOf, tagCountsOf } from '../../utils/noteCounts'
import type { useLibraryStore } from '../../stores/libraryStore'
import type { useNoteListStore } from '../../stores/noteListStore'
import type { useNoteScope } from '../useNoteScope'

type Deps = {
  library: ReturnType<ReturnType<typeof useLibraryStore>>
  list: ReturnType<ReturnType<typeof useNoteListStore>>
  scope: ReturnType<typeof useNoteScope>
}

export function useScopeSummary(deps: Deps) {
  const { library, list, scope } = deps
  const { workspaceNotes } = scope

  const isAllNotes = computed(
    () =>
      !list.collection &&
      !list.pinnedOnly &&
      !list.unreadOnly &&
      !list.notebookId &&
      !list.tag &&
      !list.status,
  )

  const scopeTitle = computed(() => {
    if (list.collection === 'trash') return 'Trash'
    if (list.collection === 'templates') return 'Note Templates'
    if (list.pinnedOnly) return 'Pinned notes'
    if (list.unreadOnly) return 'Unread'
    const parts: string[] = []
    if (list.notebookId) parts.push(library.notebookName(list.notebookId))
    if (list.tag) parts.push(`# ${list.tag}`)
    if (list.status) parts.push(list.status)
    return parts.join(' · ') || 'All Notes'
  })

  const scopeStatusCounts = computed(() => statusCountsOf(workspaceNotes.value))

  const scopeTagCounts = computed(() => tagCountsOf(workspaceNotes.value))

  const selectedNote = computed(() => library.findNote(list.noteId))

  return {
    isAllNotes,
    scopeTitle,
    scopeStatusCounts,
    scopeTagCounts,
    selectedNote,
  }
}
