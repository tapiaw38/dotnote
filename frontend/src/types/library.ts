import type { TemplateEntry } from './templates'
export const noteStatuses = [
  'Active',
  'On hold',
  'Completed',
  'Dropped',
] as const

export type NoteStatus = (typeof noteStatuses)[number]

export type Notebook = {
  id: string
  name: string
  parentId: string | null
  icon?: string
  order?: number
}

export type Published = {
  gistId: string
  url: string
  updatedAt: number
}

export type Revision = {
  title: string
  body: string
  updatedAt: number
  savedAt: number
}

export type NoteOrigin = {
  client: string
  project: string
  branch: string
  commit: string
  at: number
}

export type Note = {
  id: string
  notebookId: string | null
  title: string
  body: string
  tags: string[]
  status: NoteStatus
  updatedAt: number
  createdAt?: number
  pinned?: boolean
  deletedAt?: number
  sourceTemplateId?: string
  agentUnread?: boolean
  conflictCopy?: boolean
  origin?: NoteOrigin
  published?: Published
  order?: number
  revisions?: Revision[]
}

export type LibraryTemplate = {
  id: string
  title: string
  body: string
}

export type DayActivity = {
  created: number
  edited: number
}

export type Library = {
  notebooks: Notebook[]
  notes: Note[]
  templates?: LibraryTemplate[]
  activity?: Record<string, DayActivity>
}

export const noteOrders = [
  ['title-asc', 'Title: A → Z'],
  ['title-desc', 'Title: Z → A'],
  ['created-desc', 'Date Created: New → Old'],
  ['created-asc', 'Date Created: Old → New'],
  ['updated-desc', 'Date Updated: New → Old'],
  ['updated-asc', 'Date Updated: Old → New'],
  ['manual', 'Manual'],
] as const

export type NoteOrder = (typeof noteOrders)[number][0]

export type NoteQuery = {
  notebookId: string | null
  search: string
  tag: string
  status: string
  pinnedOnly: boolean
  order: NoteOrder
}

export type Collection = 'trash' | 'templates' | null

export type NotebookTemplateOption = {
  id: string
  title: string
  description: string
}

export type CollectionItem = {
  id: string
  title: string
  body: string
  group: string
  deletedAt?: number
  notebookId?: string | null
  template?: TemplateEntry
}

export type NotebookRow = {
  book: Notebook
  depth: number
  nested: boolean
  collapsed: boolean
}

export type QuickEntry = {
  label: string
  kind: string
  open: () => void
}

export type NoteText = { title: string; body: string }

export type BulkOp = {
  kind: string
  notebookId?: string | null
  tag?: string
  status?: string
  pinned?: boolean
}

export type SaveStatus = 'saved' | 'saving' | 'failed'

export type PendingSave = { id: string; title?: string; body?: string }

export type SaveOutcome = { note: Note; copy: Note | null }

export type SaveHandlers = {
  saved: (note: Note, keepText: boolean) => void
  conflicted: (id: string, outcome: { note: Note; copy: Note }) => void
  settled: () => Promise<void>
  failed: (error: unknown) => void
}

export type VisibleQuery = Omit<NoteQuery, 'order'> & { unreadOnly: boolean }

export type SearchTerm = { field: '' | 'title'; value: string }

export type SearchResult = { ids: string[]; terms: SearchTerm[] }

export type TextPart = { text: string; hit: boolean }

export type TaskProgress = { done: number; total: number }

export type Backlink = {
  noteId: string
  title: string
  notebookId: string | null
  lines: { line: number; text: string }[]
}
