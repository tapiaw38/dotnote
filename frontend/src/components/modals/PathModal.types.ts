import type { PathPurpose } from '../../types/modal'

export type PathModalProps = {
  purpose: PathPurpose
  notebookId?: string | null
  noteId?: string
}
