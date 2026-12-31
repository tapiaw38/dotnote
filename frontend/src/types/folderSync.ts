export type FolderBinding = {
  notebookId: string
  folder: string
  conflicts: number
  lastError: string
  only: string[]
  state: 'active' | 'paused' | 'error'
  branch: string
  missing: { noteId: string; path: string }[]
}

export type RelinkPreview = {
  previous: string
  folder: string
  known: number
  matched: number
  created: number
  updated: number
  edited: number
  imported: number
  conflicts: number
}

export type FolderCandidate = {
  folder: string
  matched: number
  identical: number
  total: number
  preferred: boolean
}

export type PausedNotice = {
  notebookId: string
  folder: string
  suggestion: FolderCandidate | null
}
