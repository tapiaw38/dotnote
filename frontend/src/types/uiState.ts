import type { AgentPanelLayout } from './agent'
import type { Collection } from './library'
import type { EditorView } from './layout'

export type UiStateDocument = {
  view?: EditorView
  theme?: 'system' | 'light' | 'dark'
  sidebarWidth?: number | null
  listWidth?: number | null
  sidebarHidden?: boolean
  lineNumbers?: boolean
  statusesOpen?: boolean
  tagsOpen?: boolean
  tagsByCount?: boolean
  notebooksByCount?: boolean
  collapsed?: string[]
  notebookId?: string | null
  noteId?: string | null
  workspaceId?: string | null
  collection?: Collection
  pinnedOnly?: boolean
  tag?: string
  status?: string
  agentPanel?: AgentPanelLayout
  recentCommands?: string[]
  recentNotes?: string[]
}
