import type { Ref } from 'vue'

export type NoteListHeaderEmits = {
  sort: []
  filter: []
}

export type NoteListHeaderExpose = {
  sortButton: Ref<HTMLButtonElement | null>
  filterButton: Ref<HTMLButtonElement | null>
}
