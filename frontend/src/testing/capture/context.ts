import type { UnwrapNestedRefs } from 'vue'
import type { useLibrary } from '../../composables/useLibrary'
import type { useNoteList } from '../../composables/useNoteList'
import type { useTemplates } from '../../composables/useTemplates'
import type { useModalStore } from '../../stores/modalStore'

export type CaptureContext = {
  name: string
  modal: ReturnType<typeof useModalStore>
  library: UnwrapNestedRefs<
    ReturnType<typeof useLibrary> &
      ReturnType<typeof useTemplates> &
      ReturnType<typeof useNoteList>
  >
  noteId: string
}
