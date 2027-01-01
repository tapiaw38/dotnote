import type { Text } from '@codemirror/state'
import type { CodeSnippet } from '../types/webpage'
import type { AutocompleteHooks } from './autocomplete'
import type { WrapMode } from './wrapping'

export type FormatKind = 'bold' | 'italic' | 'code' | 'strikethrough'

export type BlockKind =
  | 'heading'
  | 'quote'
  | 'bullet'
  | 'ordered'
  | 'task'
  | 'indent'
  | 'outdent'
  | 'link'
  | 'fence'

export type EditorPreferences = {
  wrap: boolean
  wrapMode?: WrapMode
  spellcheck: boolean
  highlightActiveLine: boolean
  cursorScrollMargin: number
  inlineImageWidgets?: boolean
  hideTableToolbar?: boolean
  vimSystemClipboard?: boolean
  vimMappings?: string
}

export type SuggestionTransport = {
  suggest: (context: SuggestionContext) => Promise<string | null | undefined>
  cancel: (id?: string) => void | Promise<void>
  title?: () => string
  linkedNoteId?: () => string | null
  delay?: number
}

export type SuggestionContext = {
  id?: string
  title?: string
  heading?: string
  before: string
  after: string
  noteId?: string
  links?: string[]
}

export type PasteLinks = {
  title: (url: string) => Promise<string | null>
  snippet: (url: string) => Promise<CodeSnippet | null>
}

export type EditorCallbacks = {
  pasteLinks?: PasteLinks
  change: (id: string, body: string) => void
  suggestions?: SuggestionTransport
  editWithAI?: () => void
  vimEx?: (command: string, args: string) => void
  resolveNoteLink?: (id: string) => string | null
  autocomplete?: AutocompleteHooks
  openImage?: (src: string, alt: string) => void
}

export type EditorCommand =
  | 'cut'
  | 'copy'
  | 'paste'
  | 'delete'
  | 'selectAll'
  | 'find'
  | 'selectNextOccurrence'
  | 'selectAllOccurrences'

export type CapturedRange = {
  id: string
  doc: Text
  from: number
  to: number
  text?: string
}

export type RemovedBlock = {
  at: number
  lines: string[]
}

export type LineChanges = {
  added: number[]
  removed: RemovedBlock[]
}

export type ChangeHunk = {
  at: number
  added: number[]
  removed: RemovedBlock[]
}

export type MarkPhase = 'unseen' | 'seen' | 'fading' | 'faded' | 'gone'

export type TrackedHunk = {
  id: number
  phase: MarkPhase
  position: number
  added: number[]
  removed: { position: number; side: -1 | 1; lines: string[] }[]
}

export type PendingChanges = {
  id: string
  previous: string
}

export type MarkdownEditor = {
  showChanges: (previous: string, jump?: boolean) => void
  pendingChanges: () => PendingChanges | null
  clearChanges: () => void
  setNote: (id: string | null, body?: string, reload?: boolean) => void
  applyRemote: (id: string, body: string) => boolean
  setLineNumbers: (enabled: boolean) => void
  setPreferences: (preferences: EditorPreferences) => void
  refreshImages: () => void
  setSuggestions: (enabled: boolean) => void
  setVim: (enabled: boolean, relative?: boolean) => Promise<void>
  focus: () => void
  getBody: () => string
  goToLine: (number: number) => void
  selectLines: (from: number, to: number) => void
  insert: (text: string) => void
  insertBlock: (text: string) => void
  typeText: (text: string) => void
  format: (kind: FormatKind) => void
  block: (kind: BlockKind) => void
  undo: () => void
  redo: () => void
  command: (name: EditorCommand) => void
  captureRange: () => CapturedRange | null
  applyRange: (target: CapturedRange | null, text: string) => boolean
  destroy: () => void
}

export type EditorSession = {
  activeId: string | null
  applyingRemote: boolean
}
