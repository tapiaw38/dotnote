import { nextTick, onBeforeUnmount, onMounted, type Ref } from 'vue'
import { useUiStore } from '../stores/uiStore'
import { useEditorSettings } from './useEditorSettings'
import { useNoteList } from './useNoteList'

export function useNoteListKeys(noteList: Ref<HTMLDivElement | null>) {
  const list = useNoteList()
  const { settings } = useEditorSettings()
  const ui = useUiStore()

  let vimMove = Promise.resolve()
  function onVimNoteKey(event: KeyboardEvent) {
    const target = event.target as Element | null
    if (
      !settings.value.vimMode ||
      list.collection.value ||
      document.querySelector('dialog[open], [role="dialog"], [role="menu"]') ||
      event.ctrlKey ||
      event.altKey ||
      event.metaKey ||
      event.isComposing ||
      target?.closest(
        'input,textarea,select,[contenteditable=true],[role=menu],dialog',
      ) ||
      (target?.closest('button') && !target.closest('button.note-item')) ||
      target?.closest('.note-item-book') ||
      (event.key !== 'j' && event.key !== 'k')
    )
      return
    const direction = event.key === 'j' ? 1 : -1
    const cardHadFocus = !!target?.closest('button.note-item')
    event.preventDefault()
    vimMove = vimMove.then(async () => {
      const notes = list.scopedNotes.value
      const current = notes.findIndex((note) => note.id === list.noteId.value)
      const next = notes[current + direction]
      if (!next) return
      list.clearSelection()
      await list.selectNoteById(next.id)
      ui.rememberNote(next.id)
      await nextTick()
      if (cardHadFocus) {
        const card = [
          ...(noteList.value?.querySelectorAll<HTMLElement>('[data-note]') ??
            []),
        ].find((item) => item.dataset.note === next.id)
        card?.focus({ preventScroll: true })
      }
    })
  }

  function onListKeyDown(event: KeyboardEvent) {
    if (!event.ctrlKey || event.shiftKey || event.altKey || event.metaKey)
      return
    if (event.key.toLowerCase() !== 'a') return
    const target = event.target as Element | null
    if (
      target?.closest('input, textarea, [contenteditable="true"], .cm-editor')
    )
      return
    if (!target?.closest('.list-pane')) return
    event.preventDefault()
    list.selectAllVisible()
  }
  onMounted(() => window.addEventListener('keydown', onListKeyDown, true))
  onBeforeUnmount(() =>
    window.removeEventListener('keydown', onListKeyDown, true),
  )

  return { onVimNoteKey }
}
