export type PathPurpose =
  | 'importFile'
  | 'importFolder'
  | 'importFolderAsNotebook'
  | 'syncFolder'
  | 'exportNote'
  | 'exportTree'
  | 'backupSave'
  | 'backupRestore'

export type ModalState =
  | { kind: 'templatePicker' }
  | { kind: 'saveTemplate'; noteId: string }
  | { kind: 'editTemplate'; templateId: string | null }
  | { kind: 'removeTemplate'; templateId: string }
  | { kind: 'deleteNote'; noteId: string }
  | { kind: 'outline'; noteId: string }
  | { kind: 'backlinks'; noteId: string }
  | { kind: 'linkPicker'; noteId: string }
  | { kind: 'revisions'; noteId: string }
  | { kind: 'revisionPreview'; noteId: string; index: number }
  | { kind: 'notebookName'; parentId: string | null; renameId?: string }
  | { kind: 'notebookContext'; notebookId: string }
  | { kind: 'notebookIcon'; notebookId: string }
  | { kind: 'noteContext'; noteId: string }
  | { kind: 'moveTarget'; target: 'note' | 'notebook'; id: string }
  | { kind: 'deleteNotebook'; notebookId: string }
  | {
      kind: 'path'
      purpose: PathPurpose
      notebookId?: string | null
      noteId?: string
    }
  | { kind: 'library' }
  | { kind: 'ai' }
  | { kind: 'agentProposals' }
  | { kind: 'agentReview'; proposalId: string }
  | { kind: 'guide' }
  | { kind: 'preferences'; tab?: string }
  | { kind: 'activity' }
  | { kind: 'publishNote'; noteId: string }
  | { kind: 'updatePublished'; noteId: string }
  | { kind: 'unpublishNote'; noteId: string }
