import { useNoteList } from '../../composables/useNoteList'

export function firstBodyIncludes(fragment: string) {
  return (useNoteList().selectedNote.value?.body ?? '').includes(fragment)
}
