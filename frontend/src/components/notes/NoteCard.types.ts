import type { AgentMark } from '../../types/agent'
import type { Note, SearchTerm } from '../../types/library'

export type NoteCardProps = {
  note: Note
  terms: () => SearchTerm[]
  notebookName: string
  notebookPath?: string
  notebookIcon?: string
  showPath?: boolean
  selected: boolean
  bulkSelected?: boolean
  dateValue: number
  agentMark?: AgentMark
  dragging?: boolean
  dropMark?: 'before' | 'after'
}

export type NoteCardEmits = {
  select: [id: string, event: MouseEvent]
  context: [id: string]
  openNotebook: [id: string | null]
}
