import type { UnwrapNestedRefs } from 'vue'
import type { AutocompleteHooks } from '../../editor/autocomplete'
import { noteLinkText } from '../../utils/noteLinks'
import { pickAttachment } from '../useAttachments'
import type { useLibrary } from '../useLibrary'
import type { useNoteSave } from '../useNoteSave'
import type { useNoteList } from '../useNoteList'

type Library = UnwrapNestedRefs<
  ReturnType<typeof useLibrary> &
    ReturnType<typeof useNoteSave> &
    ReturnType<typeof useNoteList>
>

export function useAutocompleteSource(library: Library): AutocompleteHooks {
  return {
    noteSuggestions: (query) => {
      const text = query.toLocaleLowerCase()
      return library.activeNotes
        .filter(
          (note) =>
            !text ||
            `${note.title}\n${note.body}`.toLocaleLowerCase().includes(text),
        )
        .sort((a, b) => b.updatedAt - a.updatedAt)
        .map((note) => ({
          id: note.id,
          title: note.title,
          body: note.body,
          notebook: library.notebookName(note.notebookId),
        }))
    },
    createNoteFromQuery: async (query) => {
      const created = await library.createLinkedNote(query)
      return created ? { id: created.id, title: created.title } : null
    },
    openNote: (id) => library.openNote(id),
    noteLinkText: (note) => noteLinkText(note),
    pickAttachment,
  }
}
