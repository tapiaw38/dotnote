import type { NoteStatus } from '../../types/library'

export type EditorBulkSummaryProps = {
  tag: string
  notebook: string
  status: NoteStatus
}

export type EditorBulkSummaryEmits = {
  'update:tag': [value: string]
  'update:notebook': [value: string]
  'update:status': [value: NoteStatus]
}
