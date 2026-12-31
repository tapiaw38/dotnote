import type { ComputedRef } from 'vue'
import { useUiStore } from '../stores/uiStore'
import type { Note } from '../types/library'
import { errorMessage } from '../utils/errors'
import { noteLinkText } from '../utils/noteLinks'

export function useNoteCopy(note: ComputedRef<Note | undefined>) {
  const ui = useUiStore()

  async function copy(value: string, message: string) {
    try {
      await navigator.clipboard.writeText(value)
      ui.notify(message)
    } catch (error) {
      ui.error = errorMessage(error)
    }
  }

  const copyID = () =>
    note.value ? copy(note.value.id, 'Note ID copied.') : undefined
  const copyPublishedLink = () =>
    note.value?.published?.url
      ? copy(note.value.published.url, 'Public link copied.')
      : undefined
  const copyLink = () =>
    note.value
      ? copy(noteLinkText(note.value), 'Markdown link copied.')
      : undefined
  const copyAddress = () =>
    note.value
      ? copy(`dotnote:${note.value.id}`, 'Note address copied.')
      : undefined

  return { copyID, copyPublishedLink, copyLink, copyAddress }
}
