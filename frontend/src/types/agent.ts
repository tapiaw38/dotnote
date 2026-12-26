import type { RelinkPreview } from './folderSync'

export type AgentClient = {
  id: string
  name: string
  project: string
  connectedAt: number
}

export type AgentActivityType =
  | 'connected'
  | 'disconnected'
  | 'searched'
  | 'read'
  | 'write'
  | 'proposed'
  | 'accepted'
  | 'rejected'
  | 'failed'
  | 'synchronized'

export type AgentActivity = {
  name: string
  type: AgentActivityType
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

export type ProposalDiffKind = 'added' | 'removed' | 'same'

export type ProposalDiffBlock = {
  kind: ProposalDiffKind
  text: string
}

export type ProposalDiffSection = {
  line: number
  blocks: ProposalDiffBlock[]
}
