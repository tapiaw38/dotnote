import type { Notebook } from '../../types/library'

export type PrefAgentNotebooksProps = {
  notebooks: Notebook[]
  books: string[]
}

export type PrefAgentNotebooksEmits = {
  toggle: [id: string, allowed: boolean]
}
