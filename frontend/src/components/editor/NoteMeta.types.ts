import type { Note, Notebook } from '../../types/library'

export type NoteMetaProps = {
  note: Note
  notebooks: Notebook[]
  knownTags: [string, number][]
  backlinkCount: number
}

export type NoteMetaEmits = {
  title: [value: string]
  notebook: [id: string | null]
  status: [value: string]
  tags: [tags: string[]]
  backlinks: []
}
