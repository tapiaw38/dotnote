import type { Ref, UnwrapNestedRefs } from 'vue'
import type { useModalStore } from '../../stores/modalStore'
import type { useUiStore } from '../../stores/uiStore'
import type { RelinkPreview } from '../../types/folderSync'
import type { PathPurpose } from '../../types/modal'
import { baseName, directoryName } from '../../utils/paths'
import type { useBackup } from '../useBackup'
import type { useFolderSync } from '../useFolderSync'
import type { useLibrary } from '../useLibrary'
import type { useLibraryIo } from '../useLibraryIo'
import type { useNoteList } from '../useNoteList'

type Deps = {
  props: {
    purpose: PathPurpose
    notebookId?: string | null
    noteId?: string
  }
  store: UnwrapNestedRefs<
    ReturnType<typeof useLibrary> & ReturnType<typeof useNoteList>
  >
  modal: ReturnType<typeof useModalStore>
  ui: ReturnType<typeof useUiStore>
  sync: UnwrapNestedRefs<ReturnType<typeof useFolderSync>>
  io: ReturnType<typeof useLibraryIo>
  backup: ReturnType<typeof useBackup>
  destination: Ref<string>
  keepSync: Ref<boolean>
  failure: Ref<string>
  relink: Ref<RelinkPreview | null>
}

export function usePathAction(deps: Deps) {
  const { props, store, modal, ui, sync, io, backup } = deps
  const { destination, keepSync, failure, relink } = deps

  async function perform(value: string) {
    const book = destination.value || null
    switch (props.purpose) {
      case 'importFile': {
        const id = await io.importFile(value, book)
        if (keepSync.value && book) {
          await sync.enable(directoryName(value), book, [baseName(value)])
        }
        modal.close()
        await store.reload()
        if (id) await store.openNote(id)
        ui.notify('Imported 1 Markdown file.')
        return
      }
      case 'importFolder':
      case 'importFolderAsNotebook': {
        const asNotebook = props.purpose === 'importFolderAsNotebook'
        const count = await io.importFolder(
          value,
          asNotebook ? store.workspaceId : book,
          asNotebook,
        )
        if (!count) {
          failure.value = 'No .md or .markdown files found in that folder.'
          return
        }
        if (keepSync.value && book) await sync.enable(value, book)
        modal.close()
        await store.reload()
        if (book) await store.showNotebook(book)
        ui.notify(
          `Imported ${count} Markdown ${count === 1 ? 'file' : 'files'}.`,
        )
        return
      }
      case 'syncFolder': {
        if (relink.value) {
          modal.close()
          await sync.relink(props.notebookId ?? '', value)
          await store.reload()
          return
        }
        await sync.enable(value, props.notebookId ?? '')
        modal.close()
        await store.reload()
        ui.notify('Folder sync is on.')
        return
      }
      case 'exportNote': {
        const result = await io.exportFile(value, props.noteId ?? '')
        modal.close()
        ui.notify(`Exported to ${result.file || value}.`)
        return
      }
      case 'backupSave': {
        await backup.create(value)
        modal.close()
        ui.notify(`Backup saved to ${value}`)
        return
      }
      case 'backupRestore': {
        const recovery = await backup.restore(value)
        modal.close()
        await store.reload()
        await store.showAllNotes()
        if (recovery)
          ui.warn(`Library restored. Previous library saved at ${recovery}`)
        else ui.notify('Library restored.')
        return
      }
      default: {
        const result = await io.exportTree(value, props.notebookId ?? null)
        modal.close()
        const extra = result.attachments
          ? ` Included ${result.attachments} attachments.`
          : ''
        const missing = result.missingAttachments
          ? ` ${result.missingAttachments} linked attachments were missing.`
          : ''
        const summary = `Exported ${result.count} notes to ${result.folder}.${extra}${missing}`
        if (missing) ui.warn(summary)
        else ui.notify(summary)
      }
    }
  }

  return perform
}
