import { ref, type Ref } from 'vue'
import { useLibrary } from './useLibrary'
import { useNoteList } from './useNoteList'

export function useNoteDrag(noteList: Ref<HTMLDivElement | null>) {
  const { scopedNotes } = useNoteList()
  const { moveNoteDrop } = useLibrary()
  const draggedId = ref<string | null>(null)
  const dropTarget = ref<{ id: string; position: 'before' | 'after' } | null>(
    null,
  )

  function onNoteDragStart(event: DragEvent) {
    const card = (event.target as Element | null)?.closest<HTMLElement>(
      '[data-note]',
    )
    draggedId.value = card?.dataset.note ?? null
  }
  function onNoteDragOver(event: DragEvent) {
    if (!draggedId.value || !event.dataTransfer) return
    const card = (event.target as Element | null)?.closest<HTMLElement>(
      '[data-note]',
    )
    const target = card
      ? scopedNotes.value.find((note) => note.id === card.dataset.note)
      : scopedNotes.value[scopedNotes.value.length - 1]
    const dragged = scopedNotes.value.find(
      (note) => note.id === draggedId.value,
    )
    if (
      !target ||
      !dragged ||
      target === dragged ||
      Boolean(target.pinned) !== Boolean(dragged.pinned)
    ) {
      dropTarget.value = null
      return
    }
    event.preventDefault()
    event.dataTransfer.dropEffect = 'move'
    const box = card?.getBoundingClientRect()
    dropTarget.value = {
      id: target.id,
      position:
        box && event.clientY < box.top + box.height / 2 ? 'before' : 'after',
    }
  }
  function onNoteDragLeave(event: DragEvent) {
    if (!noteList.value?.contains(event.relatedTarget as Node | null))
      dropTarget.value = null
  }
  function onNoteDrop(event: DragEvent) {
    const id = draggedId.value
    const target = dropTarget.value
    onNoteDragEnd()
    if (!id || !target) return
    event.preventDefault()
    void moveNoteDrop(id, target.id, target.position)
  }
  function onNoteDragEnd() {
    draggedId.value = null
    dropTarget.value = null
  }

  return {
    draggedId,
    dropTarget,
    onNoteDragStart,
    onNoteDragOver,
    onNoteDragLeave,
    onNoteDrop,
    onNoteDragEnd,
  }
}
