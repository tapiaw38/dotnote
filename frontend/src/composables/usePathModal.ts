import { computed, reactive, ref } from 'vue'
import { useModalStore } from '../stores/modalStore'
import { useUiStore } from '../stores/uiStore'
import type { RelinkPreview } from '../types/folderSync'
import type { PathPurpose } from '../types/modal'
import { errorMessage } from '../utils/errors'
import { notebookMenuItems } from '../utils/notebookItems'
import { pathModalCopy } from '../utils/pathModalCopy'
import { usePathAction } from './pathModal/perform'
import { useBackup } from './useBackup'
import { useFolderSync } from './useFolderSync'
import { useLibrary } from './useLibrary'
import { useLibraryIo } from './useLibraryIo'
import { useNoteList } from './useNoteList'

export function usePathModal(props: {
  purpose: PathPurpose
  notebookId?: string | null
  noteId?: string
}) {
  const store = reactive({ ...useLibrary(), ...useNoteList() })
  const modal = useModalStore()
  const ui = useUiStore()

  const destination = ref(props.notebookId ?? '')
  const keepSync = ref(false)
  const busy = ref(false)
  const failure = ref('')
  const restorePath = ref('')
  const relink = ref<RelinkPreview | null>(null)
  const sync = reactive(useFolderSync())
  const io = useLibraryIo()
  const backup = useBackup()

  const copy = computed(() =>
    pathModalCopy(props.purpose, !!relink.value, !!restorePath.value),
  )
  const importing = computed(() => props.purpose.startsWith('import'))
  const withDestination = computed(
    () => props.purpose === 'importFile' || props.purpose === 'importFolder',
  )
  const items = computed(() =>
    notebookMenuItems(store.notebooks, { root: 'Top level / unfiled' }),
  )
  const destinationLabel = computed(
    () =>
      items.value.find((item) => item.value === destination.value)?.label ?? '',
  )

  function pick() {
    switch (props.purpose) {
      case 'importFile':
        return io.pickMarkdownFile()
      case 'backupRestore':
        return backup.pickBackupFile()
      case 'backupSave':
        return backup.pickBackupDestination()
      case 'exportNote': {
        const note = store.allNotes.find((item) => item.id === props.noteId)
        return io.pickMarkdownDestination(`${note?.title || 'note'}.md`)
      }
      default:
        return io.pickFolder()
    }
  }

  const perform = usePathAction({
    props,
    store,
    modal,
    ui,
    sync,
    io,
    backup,
    destination,
    keepSync,
    failure,
    relink,
  })

  async function start() {
    if (busy.value) return
    busy.value = true
    failure.value = ''
    try {
      if (props.purpose === 'backupRestore' && restorePath.value) {
        await perform(restorePath.value)
        return
      }
      if (props.purpose === 'syncFolder' && relink.value) {
        await perform(relink.value.folder)
        return
      }
      const picked = await pick()
      if (!picked) {
        failure.value = 'Cancelled. No changes made.'
        return
      }
      if (props.purpose === 'backupRestore') {
        restorePath.value = picked
        return
      }
      if (props.purpose === 'syncFolder') {
        const current = (await sync.status()).find(
          (item) => item.notebookId === props.notebookId,
        )
        if (current) {
          relink.value = await sync.checkRelink(props.notebookId ?? '', picked)
          return
        }
      }
      await perform(picked)
    } catch (error) {
      failure.value = errorMessage(error)
    } finally {
      busy.value = false
    }
  }

  return {
    destination,
    keepSync,
    busy,
    failure,
    restorePath,
    relink,
    copy,
    importing,
    withDestination,
    items,
    destinationLabel,
    start,
  }
}
