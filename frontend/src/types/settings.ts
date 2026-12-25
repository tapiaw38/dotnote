import type { EditorSettings, ShortcutBinding } from './editor'
import type { NoteOrder } from './library'

export type WorkspaceSettings = EditorSettings & {
  order: NoteOrder
  defaultNotebook: string | null
  shortcuts: Record<string, ShortcutBinding>
}

export type Onboarding = {
  hidden: boolean
  completed: string[]
}
