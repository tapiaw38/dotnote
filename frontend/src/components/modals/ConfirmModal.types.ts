export type ConfirmModalProps = {
  kind:
    | 'deleteNote'
    | 'removeTemplate'
    | 'deleteNotebook'
    | 'publishNote'
    | 'updatePublished'
    | 'unpublishNote'
  targetId: string
}
