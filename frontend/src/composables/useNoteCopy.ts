import type { ComputedRef } from 'vue'
import { shareService } from '../services/bridge/shareService'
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
  const copyContent = () =>
    note.value ? copy(note.value.body, 'Note copied.') : undefined

  async function shareNote() {
    const current = note.value
    if (!current) return
    if (shareService.tooLong(current.body)) {
      ui.warn('This note is too long to share. Use Copy content instead.')
      return
    }
    try {
      await shareService.shareText(
        current.title || 'Untitled note',
        current.body,
      )
    } catch (error) {
      ui.warn(errorMessage(error))
    }
  }

  return {
    copyID,
    copyPublishedLink,
    copyLink,
    copyAddress,
    copyContent,
    shareNote,
  }
}
