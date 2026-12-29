import type { FolderBinding } from '../../types/folderSync'

export type NotebookSyncSectionProps = {
  binding: FolderBinding | null
  syncKnown: boolean
}

export type NotebookSyncSectionEmits = {
  choose: []
  disable: []
}
