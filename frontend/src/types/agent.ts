import type { RelinkPreview } from './folderSync'

export type AgentClient = {
  id: string
  name: string
  project: string
  connectedAt: number
}

export type AgentActivityType = 'read' | 'proposed' | 'accepted' | 'rejected'

export type AgentActivity = {
  name: string
  type: string
  noteId: string | null
  sessionId: string
  at: number
}

export type AgentProposalKind =
  'create' | 'patch' | 'status' | 'link' | 'relink'

export type AgentFolderLink = {
  folder: string
  files: number
  subfolders: string[]
  exports: number
  name: string
  relink: RelinkPreview | null
}

export type AgentSnapshot = {
  id: string
  title: string
  body: string
  notebookId: string | null
  updatedAt: number
  status: string
}

export type AgentProposalSummary = {
  id: string
  notebookId: string
  noteId: string
  title: string
  kind: AgentProposalKind
  name: string
  sessionId: string
  createdAt: number
  busy: boolean
}

export type AgentProposal = AgentProposalSummary & {
  before: string
  after: string
  templateId: string
  expected: AgentSnapshot | null
  link: AgentFolderLink | null
}

export type AgentState = {
  enabled: boolean
  socketPath: string
  books: string[]
  writes: boolean
  directWrite: boolean
  restoreOnLaunch: boolean
  connectionSound: boolean
  proposalSound: boolean
  clients: AgentClient[]
  pending: AgentProposalSummary[]
  activity: AgentActivity[]
}

export type AgentConfigureInput = {
  enabled: boolean
  books: string[]
  allowProposals: boolean
  directWrite?: boolean
  restoreOnLaunch: boolean
}

export type AgentOutcome = 'accepted' | 'rejected' | 'retry'

export type AgentPanelLayout = {
  expanded: boolean
  height: number
}

export type AgentEventRow = {
  key: string
  noteId: string
  type: AgentActivityType
  icon: string
  label: string
  title: string
  at: number
}

export type AgentSession = {
  id: string
  title: string
  clientName: string
  rows: AgentEventRow[]
}

export type AgentSetup = 'codex' | 'claude' | 'stdio'

export type ProposalExcerpt = {
  from: number
  before: string
  after: string
}
