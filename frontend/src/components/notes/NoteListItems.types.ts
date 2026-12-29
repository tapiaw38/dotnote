export type NoteListItemsProps = {
  draggedId: string | null
  dropTarget: { id: string; position: 'before' | 'after' } | null
}
